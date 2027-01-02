package tournament

import (
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"
	"sync/atomic"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/gameengine/per_card"
	"github.com/hexdek/hexdek/internal/hat"
)

// turnEventBudget caps the work a single turn may do, measured in
// events logged (gs.EventsLogged) since the turn started. When the
// budget is exceeded the remaining phases fast-forward to cleanup.
//
// This replaces the pre-r62 wall-clock budget (15s of host time): a
// time-based cutoff made seeded games nondeterministic — a slow CI box
// silently changed game outcomes, voiding Loki's `--games N --seed S`
// repro contract, ELO parity, and replay verification. Events logged
// is a deterministic work-volume proxy: a normal Commander turn logs
// tens-to-hundreds of events, a trigger-storm turn a few thousand
// (maxTriggerFiresPerTurn caps trigger fires at 1000/turn), so 20k
// only trips on genuinely pathological loops the inner caps missed.
const turnEventBudget = 20000

// TakeTurn runs a full turn with no phase hook.
func TakeTurn(gs *gameengine.GameState) { takeTurnImpl(gs, nil) }

// TakeTurnWithHook runs a full turn, calling hook after each phase/step
// boundary completes. The showmatch spectator loop uses this for per-phase
// snapshot broadcasts and pacing delays.
func TakeTurnWithHook(gs *gameengine.GameState, hook func(*gameengine.GameState)) {
	takeTurnImpl(gs, hook)
}

// TurnRunnerForRollout returns a TurnRunnerFunc suitable for injection
// into MCTSHat.TurnRunner.
func TurnRunnerForRollout() func(gs *gameengine.GameState) {
	return func(gs *gameengine.GameState) {
		takeTurnImpl(gs, nil)
		gameengine.StateBasedActions(gs)
	}
}

// takeTurn runs a single player's full turn — beginning / main1 / combat
// / main2 / ending — using the Hat on each seat for decisions.
//
// Mirrors scripts/playloop.py :: take_turn exactly:
//
//	beginning_phase:
//	  untap_step(active_seat)   — §502: untap permanents, reset per-turn
//	                              flags, ScanExpiredDurations for
//	                              "until your next turn" effects.
//	  upkeep_step               — §503: FirePhaseTriggers("upkeep") +
//	                              FireDelayedTriggers (upkeep).
//	  draw_step                 — §504: active draws one (turn 1 skip).
//	main_phase_1                — §505: play land + cast loop.
//	combat_phase                — §506-§511 (already ported).
//	extra_combats               — while PendingExtraCombats > 0: another
//	                              combat phase (Aggravated Assault etc.).
//	main_phase_2                — §505: cast loop only.
//	end_step                    — §513: FirePhaseTriggers("end_step") +
//	                              FireDelayedTriggers (end_of_turn).
//	cleanup_step                — §514: ScanExpiredDurations + CleanupHandSize.
//
// Per-seat "played_land_this_turn" state lives on gs.Flags keyed by
// seat index so concurrent games stay isolated.
func takeTurnImpl(gs *gameengine.GameState, hook func(*gameengine.GameState)) {
	if gs == nil {
		return
	}
	active := gs.Active
	if active < 0 || active >= len(gs.Seats) {
		return
	}
	seat := gs.Seats[active]
	if seat == nil || seat.Lost {
		return
	}

	// Conviction concession — let the hat scoop if it sees no path to winning.
	if seat.Hat != nil && seat.Hat.ShouldConcede(gs, active) {
		gameengine.ConcedeGame(gs, active)
		return
	}

	// Per-turn work budget (deterministic): if any single turn logs
	// more than turnEventBudget events, skip remaining phases. Prevents
	// pathological turns (runaway loops the trigger caps missed) from
	// burning the entire game — and, unlike the old wall-clock budget,
	// trips identically on every host for the same seed.
	turnStartEvents := gs.EventsLogged
	budgetEventEmitted := false
	turnOverBudget := func() bool {
		// Wall-clock backstop, checked at the same phase boundaries.
		// The event budget below is deterministic and stays primary —
		// but it can only catch a runaway that LOGS. A spin that emits
		// no events never moves EventsLogged, so it is invisible here.
		// That is the 2026-10-08 production shape: one game held a core
		// for sixteen days with the grinder's turn counter frozen and
		// not one loop guard fired. The deadline is opt-in and unarmed
		// by default, so deterministic callers (tests, parity, the
		// correctness harness) behave exactly as before; only a caller
		// that arms one — the live grinder — can trip it.
		if gameengine.CheckGameDeadline(gs, "turn_phase_boundary") {
			return true
		}
		used := gs.EventsLogged - turnStartEvents
		if used <= turnEventBudget {
			return false
		}
		if !budgetEventEmitted {
			budgetEventEmitted = true
			gs.LogEvent(gameengine.Event{
				Kind: "turn_budget_exceeded",
				Seat: active,
				Details: map[string]interface{}{
					"turn":          gs.Turn,
					"phase":         gs.Phase,
					"step":          gs.Step,
					"events_logged": used,
					"budget":        turnEventBudget,
				},
			})
		}
		return true
	}

	gs.LogEvent(gameengine.Event{
		Kind: "turn_start",
		Seat: active,
		Details: map[string]interface{}{
			"turn": gs.Turn,
			"rule": "500.1",
		},
	})

	// turnEndingNow is a local helper that checks + consumes the
	// "turn_ending_now" flag set by Sundial of the Infinite (or any
	// "end the turn" effect per CR §724, Ending Turns and Phases).
	// When true, the turn loop
	// must skip remaining phases and jump directly to cleanup.
	turnEndingNow := func() bool {
		if gs.Flags != nil && gs.Flags["turn_ending_now"] > 0 {
			return true
		}
		return false
	}
	// fastForwardCleanup runs the cleanup step when "end the turn"
	// fires mid-turn. CR §724.1d: "The current phase and/or step ends.
	// ... The game skips straight to the cleanup step; skip any phases
	// or steps between this phase or step and the cleanup step."
	//
	// The number here was §712.5b until r101. That rule exists, which is
	// why the crcite dangling gate never objected — it is "Hanweir
	// Garrison and Hanweir Battlements meld to form Hanweir, the
	// Writhing Township." §712 is Double-Faced Cards; ending the turn is
	// §724.
	fastForwardCleanup := func() {
		// Consume the flag so it doesn't fire again.
		delete(gs.Flags, "turn_ending_now")
		gs.LogEvent(gameengine.Event{
			Kind: "turn_ending_fast_forward",
			Seat: active,
			Details: map[string]interface{}{
				"rule": "724.1d",
			},
		})
		// §514.1 discard to hand size.
		gs.Phase, gs.Step = "ending", "cleanup"
		gameengine.CleanupHandSize(gs, active, 7)
		// §514.2 expirations.
		gameengine.ScanExpiredDurations(gs, gs.Phase, gs.Step)
		gs.InvalidateCharacteristicsCache()
		gameengine.StateBasedActions(gs)
		// CR §702.35a — close any madness windows opened by the cleanup
		// discard so declined cards reach the graveyard (see the end-of-turn
		// backstop below; this fast-forward path also discards).
		gameengine.ResolveMadnessWindow(gs, -1)
		gs.Snapshot()
	}

	// CR §731.2a/§731.2b — day/night transition BEFORE untap. Feed the
	// PREVIOUS turn's spell count into the field EvaluateDayNightAtTurnStart
	// reads. gs.SpellsCastThisTurn still holds last turn's global cast count
	// here (it isn't zeroed until the untap step below). Before this the
	// field was populated only by the paritycheck harness, so the production
	// turn loop always read 0 → day always flipped to night on turn 2
	// (last == 0) and night never reverted (last never ≥ 2): daybound
	// werewolves stuck on their nightbound back face forever. Mirrors
	// paritycheck.go's `SpellsCastByActiveLastTurn = ending.SpellsCastThisTurn`.
	//
	// #1379 — CR 502.2 counts only the previous turn's ACTIVE player's
	// spells; gs.SpellsCastThisTurn is every player's, so an opponent's
	// instant during that turn kept it day.
	gs.SpellsCastByActiveLastTurn = gameengine.SpellsCastByActiveDuringCurrentTurn(gs)
	gameengine.EvaluateDayNightAtTurnStart(gs)

	// Reset every "this turn" tally for every seat (the engine's single
	// reset site; UntapAll repeats the call as a no-op). After day/night,
	// which reads last turn's gs.SpellsCastThisTurn; before the untap step,
	// so nothing that happens during this turn is wiped.
	gameengine.ResetTurnTallies(gs, active)

	// =========================================================
	// BEGINNING PHASE (§500-§504)
	// =========================================================

	{
		// §502 Untap step.
		gs.Phase, gs.Step = "beginning", "untap"
		gameengine.ScanExpiredDurations(gs, gs.Phase, gs.Step)
		gs.InvalidateCharacteristicsCache()
		gameengine.FireDelayedTriggers(gs, gs.Phase, gs.Step)
		gameengine.UntapAll(gs, active)
		// §502 trigger: cards like Rasputin Dreamweaver and Seedborn Muse
		// listen for the untap_step event to snapshot or react to untap state.
		gameengine.FireCardTrigger(gs, "untap_step", map[string]interface{}{
			"active_seat": active,
		})
		// Per-turn bookkeeping: drain mana pool, reset lands-played.
		//
		// Mana drains via the canonical DrainAllPools so the CR §106.4a
		// exemption set (Upwelling "any" / Omnath-style color retention /
		// Cabal Coffers-style etc.) is honored. The previous direct
		// `seat.ManaPool = 0 ; seat.Mana.Clear()` zeroed unconditionally,
		// wiping mana that Upwelling explicitly says should persist across
		// the cleanup → untap boundary. The drain is logically the §106.4
		// firing on the PRIOR turn's cleanup step ending (cleanup is the
		// last step of the ending phase; per CR §514 it runs to completion
		// without a priority window, so no DrainAllPools call lives there —
		// this start-of-untap call is the canonical place to fire it).
		gameengine.DrainAllPools(gs, "ending", "cleanup")
		clearPlayedLand(gs, active)
		// Expire one-shot "additional land this turn" grants from a prior turn
		// before this turn's land plays (continuous grants persist).
		clearOneShotLandDrops(gs, active)
		gs.PendingExtraCombats = nil
		gs.CurrentCombatRestriction = ""
		// Snapshot life for end-step "life lost this turn" checks (Book of Vile Darkness).
		if seat.Flags == nil {
			seat.Flags = map[string]int{}
		}
		seat.Flags["life_at_turn_start"] = seat.Life
		if hook != nil {
			hook(gs)
		}

		// §503 Upkeep.
		gameengine.DrainAllPools(gs, gs.Phase, gs.Step) // CR 106.4
		gs.Phase, gs.Step = "beginning", "upkeep"
		gameengine.ScanExpiredDurations(gs, gs.Phase, gs.Step)
		gs.InvalidateCharacteristicsCache()
		gameengine.FireDelayedTriggers(gs, gs.Phase, gs.Step)
		gameengine.FirePhaseTriggers(gs, gs.Phase, gs.Step)
		// FirePhaseTriggers (just above) already fans out the per_card
		// "upkeep" handlers, which share the canonical event with
		// "upkeep_controller"; firing it again here ran every such handler
		// twice per step (The One Ring drained double, Nekusar drew two).
		// CR §702.62a/§702.63a/§702.32a — at the beginning of the active player's
		// upkeep, count down the time-counter family: suspend (remove a time
		// counter from each suspended card, casting it for free at zero) and
		// vanishing/fading (remove a counter from each such permanent, sacrificing
		// when the last is gone). Mirrors how TickSagaChapters is wired at
		// precombat main. Suspend can put a free spell on the stack, so drain +
		// SBA after; the StateBasedActions/drainStack below also covers it.
		gameengine.TickSuspendCounters(gs, active)
		gameengine.TickTimeFadeCounters(gs, active)
		gameengine.StateBasedActions(gs)
		drainStack(gs)
		if gs.CheckEnd() || seat.Lost {
			return
		}
		// CR §722 — at the beginning of the upkeep of the player who has the
		// INITIATIVE, that player ventures into the Undercity. Previously the
		// recurring upkeep venture was unwired (only the on-take venture in
		// TakeInitiative fired), so the initiative-holder never progressed the
		// dungeon on subsequent turns.
		if gameengine.HasInitiative(gs, active) {
			gameengine.VentureIntoDungeon(gs, active)
			gameengine.StateBasedActions(gs)
			drainStack(gs)
			if gs.CheckEnd() || seat.Lost {
				return
			}
		}
		// §503 opponent upkeep: cards like Slicer, Hired Muscle trigger on
		// each opponent's upkeep (i.e. the upkeep of any non-active player).
		for _, opp := range gs.Opponents(active) {
			gameengine.FireCardTrigger(gs, "upkeep_opponent", map[string]interface{}{
				"seat": opp,
			})
		}
		gameengine.StateBasedActions(gs)
		// Drain the stack: resolve any triggered abilities pushed during
		// upkeep (e.g., Mystic Remora, Smothering Tithe, Rhystic Study).
		// Per CR §503.1, players get priority during the upkeep step before
		// moving to the draw step.
		drainStack(gs)
		if gs.CheckEnd() || seat.Lost {
			return
		}
		// §503.1 priority window: after upkeep triggers resolve, the active
		// player may activate instant-speed abilities and cast instants.
		// This is where Braid of Fire mana gets spent, Necropotence draws
		// happen, and flash creatures enter. APNAP: opponents also receive a
		// window here to hold up instant-speed interaction (CR §405.3).
		runInstantPriorityAPNAP(gs, active)
		if gs.CheckEnd() || seat.Lost {
			return
		}
		if turnEndingNow() {
			fastForwardCleanup()
			return
		}
		if hook != nil {
			hook(gs)
		}

		gameengine.DrainAllPools(gs, gs.Phase, gs.Step) // CR 106.4
		// §103.8a: only the starting player in two-player games skips the first draw step.
		gs.Phase, gs.Step = "beginning", "draw"
		if !skipsOpeningDraw(gs, active) {
			if gameengine.NecropotenceSkipsDraw(gs, active) {
				gs.LogEvent(gameengine.Event{
					Kind: "skip_draw", Seat: active,
					Source:  "Necropotence",
					Details: map[string]interface{}{"rule": "504.1"},
				})
			} else {
				drawTop(gs, active)
			}
			// FirePhaseTriggers dispatches draw_step_controller via its alias.
			gameengine.FirePhaseTriggers(gs, gs.Phase, gs.Step)
			gameengine.StateBasedActions(gs)
			// Drain triggers from draw step (e.g., Orcish Bowmasters).
			drainStack(gs)
			if gs.CheckEnd() || seat.Lost {
				return
			}
			// §504.1 priority window: players get priority after the draw and
			// after draw-step triggers resolve. Instant-speed actions before
			// moving to main phase (e.g., Brainstorm in response to draw trigger,
			// flash creatures, Teferi's Protection before main). APNAP — opponents
			// receive a window too (CR §405.3).
			runInstantPriorityAPNAP(gs, active)
			if gs.CheckEnd() || seat.Lost {
				return
			}
		}
		if turnEndingNow() {
			fastForwardCleanup()
			return
		}
		if hook != nil {
			hook(gs)
		}
	}

	// =========================================================
	// MAIN PHASE 1 (§505)
	// =========================================================
	if turnOverBudget() {
		fastForwardCleanup()
		return
	}
	gameengine.DrainAllPools(gs, gs.Phase, gs.Step) // CR 106.4
	gs.Phase, gs.Step = "main", "precombat_main"
	// "At the beginning of your next main phase" (Mana Drain).
	gameengine.FireDelayedTriggers(gs, gs.Phase, gs.Step)
	gameengine.FirePhaseTriggers(gs, gs.Phase, gs.Step)
	if gs.CheckEnd() || seat.Lost {
		return
	}
	// "At the beginning of each of your main phases" (Frontier Siege) and
	// "your precombat main phase" (Black Market Connections) handlers are
	// dispatched by FirePhaseTriggers above, batched with the rad-counter
	// trigger; firing precombat_main_controller again here ran them twice.
	gameengine.StateBasedActions(gs)
	drainStack(gs)
	if gs.CheckEnd() || seat.Lost {
		return
	}
	// Paradigm — cast free copies of paradigm-exiled cards.
	gameengine.ResolveParadigmCopies(gs, active)
	if gs.CheckEnd() || seat.Lost {
		return
	}
	runMainPhase(gs, active, true)
	gameengine.StateBasedActions(gs)
	if gs.CheckEnd() || seat.Lost {
		return
	}
	if turnEndingNow() {
		fastForwardCleanup()
		return
	}
	if hook != nil {
		hook(gs)
	}

	// =========================================================
	// COMBAT PHASE (§506-§511)
	// =========================================================
	if turnOverBudget() {
		fastForwardCleanup()
		return
	}
	runCombatWithExtras(gs, active)
	if gs.CheckEnd() || seat.Lost {
		return
	}
	if turnEndingNow() {
		fastForwardCleanup()
		return
	}

	// Obeka, Splitter of Seconds: extra upkeep steps after combat.
	if gs.Flags != nil {
		if extra := gs.Flags["obeka_extra_upkeeps"]; extra > 0 {
			gs.Flags["obeka_extra_upkeeps"] = 0
			for i := 0; i < extra && !gs.CheckEnd(); i++ {
				gameengine.DrainAllPools(gs, gs.Phase, gs.Step) // CR 106.4
				gs.Phase, gs.Step = "beginning", "upkeep"
				gs.LogEvent(gameengine.Event{
					Kind: "extra_upkeep", Seat: active,
					Details: map[string]interface{}{
						"source": "Obeka, Splitter of Seconds",
						"index":  i + 1,
						"total":  extra,
					},
				})
				gameengine.FirePhaseTriggers(gs, gs.Phase, gs.Step)
				// FirePhaseTriggers (just above) already fans out the per_card
				// "upkeep" handlers, which share the canonical event with
				// "upkeep_controller"; firing it again here ran every such handler
				// twice per step (The One Ring drained double, Nekusar drew two).
				gameengine.StateBasedActions(gs)
				drainStack(gs)
			}
			if gs.CheckEnd() || seat.Lost {
				return
			}
		}
	}
	if hook != nil {
		hook(gs)
	}

	// =========================================================
	// MAIN PHASE 2 (§505)
	// =========================================================
	if turnOverBudget() {
		fastForwardCleanup()
		return
	}
	gameengine.DrainAllPools(gs, gs.Phase, gs.Step) // CR 106.4
	gs.Phase, gs.Step = "main", "postcombat_main"
	gameengine.FireDelayedTriggers(gs, gs.Phase, gs.Step)
	// "At the beginning of your second main phase" AST triggers (Lost
	// Monarch of Ifnir; tape r8 g704). Only per_card handlers were
	// dispatched here, so the AST matcher's postcombat_main arm never ran.
	gameengine.FirePhaseTriggers(gs, "postcombat_main", "main")
	gameengine.FireCardTrigger(gs, "postcombat_main_controller", map[string]interface{}{
		"active_seat": active,
	})
	gameengine.StateBasedActions(gs)
	drainStack(gs)
	if gs.CheckEnd() || seat.Lost {
		return
	}
	runMainPhase(gs, active, false)
	gameengine.StateBasedActions(gs)
	if gs.CheckEnd() {
		return
	}
	if turnEndingNow() {
		fastForwardCleanup()
		return
	}
	if hook != nil {
		hook(gs)
	}

	// Sphinx / Shadow of the Second Sun: extra beginning phase after
	// postcombat main. Untap, upkeep, draw — no extra main phase.
	if per_card.CheckSecondSunExtraPhase(gs, active) {
		gs.LogEvent(gameengine.Event{
			Kind: "extra_beginning_phase",
			Seat: active,
			Details: map[string]interface{}{
				"reason": "sphinx_shadow_second_sun",
			},
		})
		gameengine.DrainAllPools(gs, gs.Phase, gs.Step) // CR 106.4
		gs.Phase, gs.Step = "beginning", "untap"
		gameengine.UntapAll(gs, active)
		// Mirror the §106.4a-aware drain used by the primary untap path
		// above (Upwelling / Omnath-color-retention / per-color exemption
		// cards). The Sphinx of the Second Sun extra-beginning-phase
		// shape was previously unconditionally zeroing, defeating the
		// same exemption set in the rarer extra-untap window.
		gameengine.DrainAllPools(gs, "ending", "cleanup")
		tapAllManaSources(gs, seat)

		gameengine.DrainAllPools(gs, gs.Phase, gs.Step) // CR 106.4
		gs.Phase, gs.Step = "beginning", "upkeep"
		gameengine.FirePhaseTriggers(gs, gs.Phase, gs.Step)
		// FirePhaseTriggers (just above) already fans out the per_card
		// "upkeep" handlers, which share the canonical event with
		// "upkeep_controller"; firing it again here ran every such handler
		// twice per step (The One Ring drained double, Nekusar drew two).
		gameengine.StateBasedActions(gs)
		drainStack(gs)
		if gs.CheckEnd() || seat.Lost {
			return
		}
		runInstantPriorityAPNAP(gs, active)
		if gs.CheckEnd() || seat.Lost {
			return
		}

		gameengine.DrainAllPools(gs, gs.Phase, gs.Step) // CR 106.4
		gs.Phase, gs.Step = "beginning", "draw"
		drawTop(gs, active)
		gameengine.StateBasedActions(gs)
		drainStack(gs)
		if gs.CheckEnd() || seat.Lost {
			return
		}
	}

	// =========================================================
	// ENDING PHASE (§513-§514)
	// =========================================================

	// §513 End step.
	gameengine.DrainAllPools(gs, gs.Phase, gs.Step) // CR 106.4
	gs.Phase, gs.Step = "ending", "end"
	gameengine.FireDelayedTriggers(gs, gs.Phase, gs.Step)
	gameengine.FirePhaseTriggers(gs, gs.Phase, gs.Step)
	// CR §720.5 — the monarch draws at the beginning of THE MONARCH'S end step.
	// FireMonarchEndStep self-gates on gs.Active (== active here), so it draws
	// only on the monarch's own turn, not at every player's end step.
	gameengine.FireMonarchEndStep(gs)
	gameengine.StateBasedActions(gs)
	// Drain triggered abilities from end step.
	drainStack(gs)
	if gs.CheckEnd() {
		return
	}
	// §513.1 priority window: after end-step triggers resolve, players
	// get priority. Flash creatures, instant-speed removal, Restoration
	// Angel, Teferi's Protection, "at end of turn" plays all happen here.
	// APNAP — this is the highest-value non-active window: end-of-turn
	// removal and "hold up removal, cast on their end step" (CR §405.3).
	runInstantPriorityAPNAP(gs, active)
	if gs.CheckEnd() {
		return
	}
	runEndStepCycling(gs)
	if gs.CheckEnd() {
		return
	}
	if turnEndingNow() {
		fastForwardCleanup()
		return
	}
	if hook != nil {
		hook(gs)
	}

	// §514 Cleanup step with §514.3a looping.
	// CR §514.3a: "If any state-based actions are performed as a result
	// of a step [514.1-514.2], OR if any triggered abilities are waiting
	// to be put on the stack, players receive priority. Once the stack
	// is empty and all players pass in succession, another cleanup step
	// begins."
	//
	// Both disjuncts matter. The prior implementation only re-looped on
	// sbaChanged, silently skipping the trigger arm — so when a §514.1
	// discard fired a "card_discarded" trigger (Madness, Megrim, Mayhem,
	// Containment Priest-style "you may cast" cleanup-step interactions)
	// the trigger landed on the stack but the cleanup step ended without
	// granting priority. The Madness "may cast for madness cost" choice
	// requires a priority window after the trigger resolves; without it
	// the cast opportunity is silently lost. The invariants.go cleanup
	// comment (§379-383) was already documenting this contract — the
	// engine just wasn't honoring it.
	gameengine.DrainAllPools(gs, gs.Phase, gs.Step) // CR 106.4
	const maxCleanupLoops = 8                       // safety cap
	for cleanupLoop := 0; cleanupLoop < maxCleanupLoops; cleanupLoop++ {
		gs.Phase, gs.Step = "ending", "cleanup"
		preHand := len(seat.Hand)
		// §514.1 discard to hand size.
		gameengine.CleanupHandSize(gs, active, 7)
		// §514.2 expirations — clears until-EOT continuous effects, mods, damage.
		gameengine.ScanExpiredDurations(gs, gs.Phase, gs.Step)
		gs.InvalidateCharacteristicsCache() // ensure SBAs see post-expiry P/T
		sbaChanged := gameengine.StateBasedActions(gs)
		// §514.3a "triggered abilities" arm: we approximate "any trigger
		// fired during the step" by (a) discards actually happened in
		// §514.1 (every common cleanup-step trigger — Madness, Megrim,
		// Mayhem, etc. — keys off card_discarded), and (b) the stack is
		// non-empty (a triggered ability is waiting to resolve). Either
		// condition obligates priority + another cleanup pass per the rule.
		discardsHappened := len(seat.Hand) < preHand
		triggersWaiting := len(gs.Stack) > 0
		if !sbaChanged && !discardsHappened && !triggersWaiting {
			break // no SBAs, no discards, no waiting triggers — cleanup done
		}
		reason := "sba"
		switch {
		case triggersWaiting:
			reason = "triggers_waiting"
		case discardsHappened:
			reason = "discard_triggers"
		}
		gs.LogEvent(gameengine.Event{
			Kind: "cleanup_loop",
			Seat: active,
			Details: map[string]interface{}{
				"iteration": cleanupLoop + 1,
				"rule":      "514.3a",
				"reason":    reason,
			},
		})
		gameengine.PriorityRound(gs)
		if gs.CheckEnd() {
			return
		}
	}

	// CR §702.35a — close any madness cast windows still open at end of turn.
	// OnDiscardMadness exiles a discarded madness card and opens a "you may
	// cast it for its madness cost" window, but nothing previously CLOSED the
	// window, so a card the controller didn't cast strayed in exile forever
	// instead of being put into the graveyard ("If that player doesn't, they
	// put it into their graveyard"). ResolveMadnessWindow routes every still-
	// exiled madness card to its owner's graveyard (and cleans up entries for
	// cards already cast from the window). -1 closes ALL seats' windows so a
	// card discarded to an effect on an opponent's turn is handled too.
	gameengine.ResolveMadnessWindow(gs, -1)

	if hook != nil {
		hook(gs)
	}

	// Release Mindslaver control at end of turn. CR §712.6: "The effect
	// of controlling another player's turn expires at the end of that
	// turn."
	if seat.ControlledBy >= 0 {
		gs.LogEvent(gameengine.Event{
			Kind:   "mindslaver_control_end",
			Seat:   seat.ControlledBy,
			Target: active,
			Details: map[string]interface{}{
				"rule": "712.6",
			},
		})
		seat.ControlledBy = -1
	}

	// Emit full game-state snapshot at turn end. Mirrors Python's
	// game.snapshot() call at cleanup.
	gs.Snapshot()
}

// runCombatWithExtras runs combat_phase, then repeats for any pending
// extra combats queued by resolving spells/abilities (Aggravated Assault,
// Seize the Day, Moraug). CR §500.5.
func runCombatWithExtras(gs *gameengine.GameState, active int) {
	gameengine.DrainAllPools(gs, gs.Phase, gs.Step) // CR 106.4
	gs.Phase, gs.Step = "combat", "beginning_of_combat"
	gameengine.FirePhaseTriggers(gs, gs.Phase, gs.Step)
	// FIX 3: Offer combat-timing activated abilities (pump, sacrifice
	// outlets, etc.) before the full combat phase resolves.
	runCombatActivations(gs, active)
	if gs.CheckEnd() {
		return
	}
	gameengine.CombatPhase(gs)
	gameengine.StateBasedActions(gs)
	// Fire any end-of-combat delayed triggers registered during combat.
	gs.Phase, gs.Step = "combat", "end_of_combat"
	gameengine.FireDelayedTriggers(gs, gs.Phase, gs.Step)
	// Drain triggered abilities from end-of-combat step.
	drainStack(gs)
	// Extra combats loop. Pop the front of the queue, apply that
	// combat's restriction + OnBegin hook, then run a normal combat
	// phase. Entries may be added to the queue MID-LOOP (e.g. Moraug
	// landfall during the extra combat's main-equivalent steps creates
	// more entries), and the append-tail / pop-head pattern handles
	// that naturally — new entries get drained in subsequent iterations.
	for len(gs.PendingExtraCombats) > 0 && !gs.CheckEnd() {
		current := gs.PendingExtraCombats[0]
		gs.PendingExtraCombats = gs.PendingExtraCombats[1:]
		gs.CurrentCombatRestriction = current.Restriction
		gameengine.DrainAllPools(gs, gs.Phase, gs.Step) // CR 106.4
		gs.Phase, gs.Step = "combat", "beginning_of_combat"
		// Per-combat OnBegin hook (e.g. Moraug's "untap all creatures"
		// or Bumi Unleashed's "untap all lands") fires here, BEFORE
		// the beginning_of_combat trigger fires so attackers can be
		// untapped before declare-attackers reads their tap state.
		if current.OnBegin != nil {
			current.OnBegin(gs)
		}
		gameengine.FirePhaseTriggers(gs, gs.Phase, gs.Step)
		runCombatActivations(gs, active)
		if gs.CheckEnd() {
			return
		}
		gameengine.CombatPhase(gs)
		gameengine.StateBasedActions(gs)
		gs.Phase, gs.Step = "combat", "end_of_combat"
		gameengine.FireDelayedTriggers(gs, gs.Phase, gs.Step)
		drainStack(gs)
		gs.CurrentCombatRestriction = ""
	}
}

// firstActive returns the seat that was active at game start.
func firstActive(gs *gameengine.GameState) int {
	for _, ev := range gs.EventLog {
		if ev.Kind == "game_start" {
			return ev.Seat
		}
	}
	return -1
}

// RunLondonMulligan implements the London mulligan procedure (CR §103.5)
// for a single seat. Call before the first turn begins.
//
// Procedure:
//  1. Draw 7 cards.
//  2. Hat decides keep or mulligan via ChooseMulligan.
//  3. If mulligan: shuffle hand into library, draw 7 again, increment
//     mulligan count.
//  4. Repeat until keep or hand size = 0.
//  5. On keep: put N cards from hand on bottom of library (N = number
//     of mulligans taken, excluding the first free multiplayer mulligan).
func RunLondonMulligan(gs *gameengine.GameState, seatIdx int) {
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return
	}
	seat := gs.Seats[seatIdx]
	if seat == nil {
		return
	}

	mulligansTaken := 0
	freeMulligans := 0
	if len(gs.Seats) > 2 {
		freeMulligans = 1
	}
	maxMulligans := 7 + freeMulligans

	for {
		// Draw 7.
		drawN(gs, seatIdx, 7)

		if len(seat.Hand) == 0 {
			break
		}

		// With seven counted mulligans, the player must keep a hand of zero.
		// Draw seven before bottoming so the library still gets the last shuffle.
		if mulligansTaken == maxMulligans {
			break
		}
		// Hat decides.
		// Tell the hat what keeping costs: every redraw is seven cards, so
		// without this it cannot tell its first hand from its sixth and a
		// hand shape it dislikes gets mulliganed all the way to zero (#1197).
		keep := true
		if seat.Hat != nil {
			seat.MulliganBottomPending = max(0, mulligansTaken-freeMulligans)
			keep = !seat.Hat.ChooseMulligan(gs, seatIdx, seat.Hand)
			seat.MulliganBottomPending = 0
		}

		if keep {
			break
		}

		// Mulligan: shuffle hand into library, draw 7 again.
		mulligansTaken++
		gs.LogEvent(gameengine.Event{
			Kind:   "mulligan",
			Seat:   seatIdx,
			Amount: mulligansTaken,
			Details: map[string]interface{}{
				"rule":      "103.5",
				"hand_size": len(seat.Hand),
			},
		})

		// Put hand back into library.
		seat.Library = append(seat.Library, seat.Hand...)
		seat.Hand = seat.Hand[:0]

		// Shuffle library.
		if gs.Rng != nil {
			gs.Rng.Shuffle(len(seat.Library), func(i, j int) {
				seat.Library[i], seat.Library[j] = seat.Library[j], seat.Library[i]
			})
		}
	}

	// §103.5: the free multiplayer mulligan does not count toward bottoming.
	if bottomCount := max(0, mulligansTaken-freeMulligans); bottomCount > 0 && len(seat.Hand) > 0 {
		if bottomCount > len(seat.Hand) {
			bottomCount = len(seat.Hand)
		}

		var toBottom []*gameengine.Card
		if seat.Hat != nil {
			toBottom = seat.Hat.ChooseBottomCards(gs, seatIdx, seat.Hand, bottomCount)
		}
		if len(toBottom) != bottomCount {
			// Fallback: bottom the last N cards.
			if bottomCount <= len(seat.Hand) {
				toBottom = make([]*gameengine.Card, bottomCount)
				copy(toBottom, seat.Hand[len(seat.Hand)-bottomCount:])
			}
		}

		// Remove chosen cards from hand and put on bottom.
		//
		// Snapshot the choice first: a hat may hand back seat.Hand itself
		// (YggdrasilHat did when asked to bottom the whole hand). The
		// in-place removal below shifts seat.Hand's backing array, so
		// iterating an aliased toBottom skipped every other card and
		// re-read the shifted tail — one card went to the bottom twice
		// and its neighbour stayed in hand. Only a card actually taken
		// out of the hand is put on the bottom, so a bad choice can
		// never duplicate a card into the library.
		toBottom = slices.Clone(toBottom)
		for _, c := range toBottom {
			for i, h := range seat.Hand {
				if h == c {
					seat.Hand = append(seat.Hand[:i], seat.Hand[i+1:]...)
					seat.Library = append(seat.Library, c)
					break
				}
			}
		}

		gs.LogEvent(gameengine.Event{
			Kind:   "mulligan_bottom",
			Seat:   seatIdx,
			Amount: bottomCount,
			Details: map[string]interface{}{
				"rule":            "103.5",
				"mulligans_taken": mulligansTaken,
				"final_hand_size": len(seat.Hand),
			},
		})
	}

	recordMulliganHistory(gs, seatIdx, mulligansTaken)
}

// recordMulliganHistory stamps the final post-bottom opening hand and
// mulligan count onto gs.MulliganHistory[seatIdx]. Sizes the slice
// lazily to len(gs.Seats) on first write so out-of-order seat
// resolution (rare but valid) doesn't drop earlier seats.
func recordMulliganHistory(gs *gameengine.GameState, seatIdx, mulligansTaken int) {
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return
	}
	if len(gs.MulliganHistory) < len(gs.Seats) {
		grown := make([]gameengine.SeatMulliganStats, len(gs.Seats))
		copy(grown, gs.MulliganHistory)
		gs.MulliganHistory = grown
	}
	seat := gs.Seats[seatIdx]
	hand := make([]gameengine.MulliganHandEntry, 0, len(seat.Hand))
	for _, c := range seat.Hand {
		if c == nil {
			continue
		}
		entry := gameengine.MulliganHandEntry{
			Name: c.DisplayName(),
		}
		if len(c.Types) > 0 {
			entry.Types = make([]string, len(c.Types))
			copy(entry.Types, c.Types)
		}
		hand = append(hand, entry)
	}
	gs.MulliganHistory[seatIdx] = gameengine.SeatMulliganStats{
		MulligansTaken: mulligansTaken,
		OpeningHand:    hand,
	}
}

// drawN draws N cards from the top of the library into hand.
func drawN(gs *gameengine.GameState, seatIdx int, n int) {
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return
	}
	seat := gs.Seats[seatIdx]
	for i := 0; i < n; i++ {
		if len(seat.Library) == 0 {
			break
		}
		c := seat.Library[0]
		seat.Library = seat.Library[1:]
		seat.Hand = append(seat.Hand, c)
	}
}

func skipsOpeningDraw(gs *gameengine.GameState, active int) bool {
	return len(gs.Seats) == 2 && gs.Turn == 1 && active == firstActive(gs)
}

// drawTop performs the turn-based draw through the engine's draw pipeline.
func drawTop(gs *gameengine.GameState, seatIdx int) {
	gameengine.DrawForTurn(gs, seatIdx)
}

// seatCanAct reports whether a seat is still a live participant that may
// take game actions. A seat eliminated mid-turn (CR §800.4a/§800.4h) is
// marked Lost (SBA) and LeftGame (HandleSeatElimination, which also
// advances gs.Active past it), but the turn runner captured the active
// seat once at takeTurnImpl entry and keeps its hand pointers intact for
// census forensics — so without this guard the action loops below keep
// casting / activating from a DEAD seat's untouched hand while gs.Active
// already points elsewhere. That is the exact shape behind the live
// fishtank legality hits (seed 1781373913569584800 game 114: seat 1 cast
// Mox Amber during seat 2's turn = §117.1a, and tapped it with its board
// already wiped for 0 mana = §605.1a). CR §800.4h: the turn continues to
// cleanup, but the departed player performs no further actions.
func seatCanAct(seat *gameengine.Seat) bool {
	return seat != nil && !seat.Lost && !seat.LeftGame
}

// runMainPhase plays a land (pre-combat only) + adds mana + casts via
// the Hat.
// RunMainPhase lets seatIdx's player take one main phase (land drops,
// casts, activations), the way a turn does. The benchmark harness uses it
// for a decision board's deciding seat.
func RunMainPhase(gs *gameengine.GameState, seatIdx int, precombat bool) {
	runMainPhase(gs, seatIdx, precombat)
}

func runMainPhase(gs *gameengine.GameState, seatIdx int, precombat bool) {
	seat := gs.Seats[seatIdx]
	if !seatCanAct(seat) {
		return
	}

	if precombat && canPlayAnotherLand(gs, seatIdx) {
		if policy, ok := seat.Hat.(interface {
			ChoosePreLandSpell(*gameengine.GameState, int) *gameengine.Card
		}); ok {
			if card := policy.ChoosePreLandSpell(gs, seatIdx); card != nil {
				cost := gameengine.CalculateTotalCost(gs, card, seatIdx)
				reserve := reservedCyclingLand(gs, seat)
				plan, ok := gameengine.PlanFixedLandSpellPayment(gs, seat, card, cost, seat.Battlefield, reserve)
				if !ok || !tapPlannedManaLands(gs, seat, plan) {
					tapAllManaSources(gs, seat)
				}
				if slices.Contains(buildCastableList(gs, seatIdx), card) {
					_ = gameengine.CastSpell(gs, seatIdx, card, nil)
				}
				if gs.CheckEnd() || !seatCanAct(seat) {
					return
				}
			}
		}
	}

	// CR §305.2 — play up to the land-drop allowance (base 1 + extra land
	// drops). Loop so Exploration/Azusa/Dryad/Gitrog extra drops are
	// honored; stop as soon as the hat declines or has no land to play.
	// Both main phases: a land drawn after the first one (The One Ring,
	// a cantrip, a combat trigger) is still played this turn (MAS full
	// games: "no_land", a turn ended with a playable land in hand).
	for canPlayAnotherLand(gs, seatIdx) {
		if !tryPlayLand(gs, seatIdx) {
			break
		}
	}

	if precombat && tryCastOpeningSpell(gs, seat) && (gs.CheckEnd() || !seatCanAct(seat)) {
		return
	}

	planLands := canPlanMainPhaseLandCasts(gs, seat)
	if !planLands {
		tapAllManaSources(gs, seat)
	}

	// A lethal X spell in hand goes before the commander (lethal_first.go);
	// the commander retry after the cast loop still runs.
	if gs.CommanderFormat && seat.Hat != nil && !lethalXSpellInHand(gs, seatIdx) {
		tryCastCommander(gs, seatIdx)
	}

	// Cast loop, bounded to avoid infinite loops on pathological hats.
	// After each successful cast, re-tap any NEW mana sources that may
	// have entered the battlefield (e.g. a ramp spell that fetches a land
	// or an ETB artifact like Sol Ring from a tutor).
	//
	// When a cast attempt fails, we track the failed card and rebuild
	// the castable list rather than aborting the loop -- a failed Sol
	// Ring (wrong timing) shouldn't prevent casting a creature.
	var lastFailed *gameengine.Card
	for attempt := 0; attempt < 20; attempt++ {
		if !seatCanAct(seat) {
			return
		}
		var plans map[*gameengine.Card][]gameengine.SpellLandTap
		var castable []*gameengine.Card
		if planLands {
			plans = make(map[*gameengine.Card][]gameengine.SpellLandTap)
			reserve := reservedCyclingLand(gs, seat)
			castable = buildCastableListWithPayment(gs, seatIdx, func(card *gameengine.Card, cost int) bool {
				plan, ok := gameengine.PlanFixedLandSpellPayment(gs, seat, card, cost, seat.Battlefield, reserve)
				if ok {
					plans[card] = plan
				}
				return ok
			})
		} else {
			castable = buildCastableList(gs, seatIdx)
		}
		if len(castable) == 0 {
			break
		}
		var chosen *gameengine.Card
		if seat.Hat != nil {
			chosen = seat.Hat.ChooseCastFromHand(gs, seatIdx, castable)
		}
		if chosen == nil {
			break
		}
		// Infinite-loop guard: if the hat keeps choosing the same failing
		// card, break out.
		if chosen == lastFailed {
			break
		}
		if planLands {
			plan, ok := plans[chosen]
			if !ok || !tapPlannedManaLands(gs, seat, plan) {
				break
			}
		}
		// r127 — a flashback cast leaves the GRAVEYARD, so the "did the
		// hand shrink" success test cannot see it. Route on the marker
		// and measure the zone the card actually left.
		var err error
		var moved bool
		if chosen.CastingFlashback {
			beforeGY := len(seat.Graveyard)
			var res *gameengine.CostPaymentResult
			res, err = gameengine.CastFlashback(gs, seatIdx, chosen, -1)
			moved = err == nil && len(seat.Graveyard) < beforeGY
			chosen.CastingFlashback = false
			chosen.CastingEscape = false
			if err == nil && res != nil {
				gameengine.FinishGraveyardCast(gs, seatIdx, res.StackItem)
			}
		} else if chosen.CastingZoneGrant {
			// #1325 — cast from exile under its ZoneCastGrant.
			chosen.CastingZoneGrant = false
			if grant := gameengine.GetZoneCastGrant(gs, chosen); grant != nil {
				zone := gameengine.ZoneExile
				if strings.EqualFold(grant.Zone, gameengine.ZoneGraveyard) {
					zone = gameengine.ZoneGraveyard
				}
				_, err = gameengine.CastFromZone(gs, seatIdx, chosen, zone, grant, nil)
				if zone == gameengine.ZoneGraveyard {
					moved = err == nil && !cardInAnyGraveyard(gs, chosen)
				} else {
					moved = err == nil && !cardInAnyExile(gs, chosen)
				}
			}
		} else if chosen.CastingEscape {
			// r132 — escape leaves the graveyard like flashback, so the
			// same zone-aware success test applies; the graveyard also
			// shrinks by the N cards exiled to pay for it.
			beforeGY := len(seat.Graveyard)
			targets := escapeExileTargets(seat, chosen, gameengine.EscapeExileCount(chosen))
			var res *gameengine.CostPaymentResult
			res, err = gameengine.CastWithEscape(gs, seatIdx, chosen, -1, targets)
			moved = err == nil && len(seat.Graveyard) < beforeGY
			chosen.CastingEscape = false
			if err == nil && res != nil {
				gameengine.FinishGraveyardCast(gs, seatIdx, res.StackItem)
			}
		} else {
			before := len(seat.Hand)
			err = gameengine.CastSpell(gs, seatIdx, chosen, nil)
			moved = err == nil && len(seat.Hand) != before
		}
		if !moved {
			lastFailed = chosen
			continue // try again with a different card
		}
		lastFailed = nil // reset on success
		gameengine.StateBasedActions(gs)
		if gs.CheckEnd() {
			return
		}
		// The cast (or its SBA cascade) may have eliminated this seat
		// itself — CR §800.4h. Stop before tapping its now-wiped board or
		// retrying its commander; gs.Active has already advanced past it.
		if !seatCanAct(seat) {
			return
		}
		// Continue planning when the next ordinary cast can still be funded
		// from land. Fall back if a spell added a different source or mode.
		planLands = planLands && canPlanMainPhaseLandCasts(gs, seat)
		if !planLands {
			tapAllManaSources(gs, seat)
		}

		// High-urgency commander bias: for decks where the commander IS the
		// gameplan (Voltron, combo commanders, tribal lords), retry the
		// commander after every successful in-loop cast. A ramp spell may
		// have just added the missing mana, and waiting until the post-loop
		// retry means we burn the rest of the cast budget on filler the
		// deck doesn't need until the commander is on the battlefield.
		if gs.CommanderFormat && len(seat.CommandZone) > 0 {
			if highUrgencyCommanderInZone(seat) {
				tryCastCommander(gs, seatIdx)
				if gs.CheckEnd() {
					return
				}
			}
		}
	}

	// Other main-phase actions still consume the established floating pool.
	if planLands {
		tapAllManaSources(gs, seat)
	}

	// Retry commander cast after the cast loop — ramp spells may have
	// added mana sources that weren't available on the first attempt.
	// Catches the low-urgency case (single post-loop retry) and serves as
	// a backstop for high-urgency commanders if the in-loop retries above
	// all failed (e.g. spells were cast but no ramp was among them).
	if gs.CommanderFormat && seat.Hat != nil && len(seat.CommandZone) > 0 {
		tapAllManaSources(gs, seat)
		tryCastCommander(gs, seatIdx)
	}

	// --- Suspend special action (CR §702.62b) ---
	// "A player may suspend a card ... any time they could cast that card."
	// For the suspend-bearing corpus that means a main phase with an empty
	// stack. Run AFTER the cast loop so a card the Hat preferred to hard-cast
	// is already gone; the leftovers (notably the suspend-ONLY cards like
	// Lotus Bloom / Ancestral Vision that have no mana cost and so were never
	// in the castable list) are exiled with their N time counters here. This
	// is the generic entry point that makes all suspend cards reachable — the
	// upkeep tick + free-cast (TickSuspendCounters / CastSuspendedCard) then
	// take over. Special action: pays the suspend cost directly, not through
	// the normal cast/stack path.
	if seatCanAct(seat) && len(gs.Stack) == 0 {
		runSuspendPass(gs, seatIdx)
	}

	// --- Activated ability loop (FIX 1) ---
	// After casting, offer activated abilities to the Hat. Capped to
	// prevent infinite loops. Mana abilities are excluded (they resolve
	// inline via tapAllManaSources). Sacrifice-heavy boards get higher
	// caps since aristocrat strategies need multiple activations per turn.
	maxMainPhaseActivations := 5
	maxActivationsPerPerm := 2
	creatureCount := 0
	for _, p := range seat.Battlefield {
		if p != nil && p.IsCreature() {
			creatureCount++
		}
	}
	if creatureCount >= 3 {
		maxMainPhaseActivations = creatureCount + 2
		if maxMainPhaseActivations > 12 {
			maxMainPhaseActivations = 12
		}
		maxActivationsPerPerm = 3
	}
	permActCount := map[*gameengine.Permanent]int{}
	// An activation that makes progress (an opponent loses life or leaves
	// the game, or our board grows) doesn't count against either cap, and
	// its permanent may go again: a combo loop is many activations
	// (Walking Ballista pinging with Heliod's lifelink, Kiki-Jiki copying
	// Zealous Conscripts, a sacrifice outlet with Zulaport Cutthroat), and
	// the caps stopped each one after two. maxLoopActivations bounds it.
	progressed := map[*gameengine.Permanent]bool{}
	loopProgress := false
	for actCount, total := 0, 0; actCount < maxMainPhaseActivations && total < maxLoopActivations; total++ {
		if !seatCanAct(seat) {
			return
		}
		options := buildActivationOptions(gs, seatIdx, "main")
		// Filter out permanents that hit their per-turn cap.
		filtered := options[:0]
		for _, o := range options {
			if permActCount[o.Permanent] < maxActivationsPerPerm || progressed[o.Permanent] {
				filtered = append(filtered, o)
			}
		}
		if len(filtered) == 0 {
			break
		}
		chosen := seat.Hat.ChooseActivation(gs, seatIdx, filtered)
		if chosen == nil {
			break
		}
		before := gameengine.ActivationProgressOf(gs, seatIdx)
		err := gameengine.ActivateAbility(gs, seatIdx, chosen.Permanent, chosen.Ability, nil)
		if err != nil {
			break
		}
		permActCount[chosen.Permanent]++
		// A mana ability resolves inline with no priority round, so the
		// triggers its cost set off (Zulaport Cutthroat when Phyrexian
		// Altar sacrifices) are still waiting: resolve them before the
		// progress is measured.
		if len(gs.Stack) > 0 && gameengine.IsManaAbility(chosen.Permanent, chosen.Ability) {
			gameengine.PriorityRound(gs)
			gameengine.DrainStack(gs)
		}
		gameengine.StateBasedActions(gs)
		if gs.CheckEnd() {
			return
		}
		if !seatCanAct(seat) {
			return
		}
		if gameengine.ActivationProgressOf(gs, seatIdx).Beats(before) {
			progressed[chosen.Permanent] = true
			loopProgress = true
			// A creature that may be cast from the graveyard is there now
			// (Gravecrawler sacrificed to Phyrexian Altar): go back to the
			// cast pass before sacrificing anything else (recastPassAllowed).
			if graveyardCreatureCastable(seat) {
				break
			}
		} else {
			progressed[chosen.Permanent] = false
			actCount++
		}
		// Re-tap new mana sources that may have appeared from ability resolution.
		tapAllManaSources(gs, seat)
	}

	// --- Equipment equip loop ---
	// Attach unequipped equipment to the best creature on the battlefield.
	tryEquipAll(gs, seatIdx)

	// A land drawn by this phase's own spells or abilities: play it while
	// a land drop is left, then take the phase's casts again with the
	// extra mana. Each pass uses a land drop, so this ends.
	if seatCanAct(seat) && !gs.CheckEnd() && canPlayAnotherLand(gs, seatIdx) && handHasLand(seat) && tryPlayLand(gs, seatIdx) {
		runMainPhase(gs, seatIdx, false)
	}

	// A loop that made progress in the activation pass may need the cast
	// pass again: a creature sacrificed for mana is recast from the
	// graveyard with that mana (Gravecrawler with Phyrexian Altar and
	// Zulaport Cutthroat, MAS decision boards altar-*). Only with a death
	// payoff or a creature castable from the graveyard present, and at most
	// maxRecastPasses extra passes per main phase (recastPassAllowed).
	if loopProgress && seatCanAct(seat) && !gs.CheckEnd() && recastPassAllowed(gs, seatIdx) {
		runMainPhase(gs, seatIdx, false)
	}
}

// maxLoopActivations bounds the activations of one main phase, counting
// the ones that made progress.
const maxLoopActivations = 200

// maxRecastPasses bounds the extra passes a progressing loop may take in
// one main phase.
const maxRecastPasses = 3

const recastPassTurnFlag, recastPassCountFlag = "_recast_pass_turn", "_recast_pass_count"

// recastPassAllowed reports whether another main-phase pass may run for a
// loop: a death payoff or a creature castable from the graveyard is
// present, and fewer than maxRecastPasses extra passes ran in this main
// phase. It counts the pass it allows.
func recastPassAllowed(gs *gameengine.GameState, seatIdx int) bool {
	seat := gs.Seats[seatIdx]
	if !gameengine.DeathPayoffPresent(gs, seatIdx) && !graveyardCreatureCastable(seat) {
		return false
	}
	if seat.Flags == nil {
		seat.Flags = map[string]int{}
	}
	// Counted per main phase: the stamp is the turn and the step.
	stamp := (gs.Turn+1)*2 + 0
	if gs.Step == "postcombat_main" {
		stamp++
	}
	if seat.Flags[recastPassTurnFlag] != stamp {
		seat.Flags[recastPassTurnFlag] = stamp
		seat.Flags[recastPassCountFlag] = 0
	}
	if seat.Flags[recastPassCountFlag] >= maxRecastPasses {
		return false
	}
	seat.Flags[recastPassCountFlag]++
	return true
}

// graveyardCreatureCastable: a creature card in the graveyard says it may
// be cast from there (Gravecrawler, Squee).
func graveyardCreatureCastable(seat *gameengine.Seat) bool {
	for _, c := range seat.Graveyard {
		if c != nil && cardHasTypeString(c, "creature") && strings.Contains(gameengine.OracleTextLower(c), "cast this card from your graveyard") {
			return true
		}
	}
	return false
}

func handHasLand(seat *gameengine.Seat) bool {
	for _, c := range seat.Hand {
		if c != nil && isLand(c) {
			return true
		}
	}
	return false
}

// tryEquipAll scans the seat's battlefield for unattached equipment and
// equips each to the best creature available, paying the equip cost.
func tryEquipAll(gs *gameengine.GameState, seatIdx int) {
	if seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return
	}
	seat := gs.Seats[seatIdx]
	if seat == nil {
		return
	}
	for _, equip := range seat.Battlefield {
		if equip == nil || !equip.IsEquipment() || equip.AttachedTo != nil {
			continue
		}
		parts, ok := gameengine.ParseEquipCost(equip.Card)
		if !ok {
			continue
		}
		cost := parts.Mana
		gameengine.EnsureTypedPool(seat)
		if seat.Mana.Total() < cost {
			continue
		}
		if parts.Life > 0 && seat.Life <= parts.Life {
			continue
		}
		var bestTarget *gameengine.Permanent
		bestScore := -1
		equipOT := ""
		if equip.Card != nil {
			equipOT = gameengine.OracleTextLower(equip.Card)
		}
		hasDeathTrigger := strings.Contains(equipOT, "equipped creature dies") ||
			strings.Contains(equipOT, "whenever equipped creature dies")
		hasConnectTrigger := strings.Contains(equipOT, "deals combat damage")
		hasIndestructible := strings.Contains(equipOT, "indestructible")

		for _, p := range seat.Battlefield {
			if p == nil || p == equip || !p.IsCreature() || p.Controller != seatIdx {
				continue
			}
			score := gs.PowerOf(p)*2 + gs.ToughnessOf(p)

			isCommander := gs.CommanderFormat && gameengine.IsCommanderCard(gs, seatIdx, p.Card)
			if isCommander {
				score += 15
				if hasIndestructible {
					score += 10
				}
				if hasDeathTrigger {
					score += 15
				}
			} else if hasDeathTrigger {
				score += 5
			}

			hasEvasion := p.HasKeyword("flying") || p.HasKeyword("trample") ||
				p.HasKeyword("menace") || p.HasKeyword("fear") ||
				p.HasKeyword("intimidate") || p.HasKeyword("shadow") ||
				p.HasKeyword("skulk") || p.HasKeyword("horsemanship")
			if p.Card != nil {
				pot := gameengine.OracleTextLower(p.Card)
				if strings.Contains(pot, "can't be blocked") {
					hasEvasion = true
				}
			}
			if hasEvasion {
				score += 8
				if hasConnectTrigger {
					score += 12
				}
			}

			attachedCount := 0
			for _, bp := range seat.Battlefield {
				if bp != nil && bp.IsEquipment() && bp.AttachedTo == p && bp != equip {
					attachedCount++
				}
			}
			if attachedCount > 0 {
				score += attachedCount * 4
			}

			if !p.SummoningSick {
				score += 3
			}
			if score > bestScore {
				bestScore = score
				bestTarget = p
			}
		}
		if bestTarget != nil {
			gameengine.ActivateEquip(gs, seatIdx, equip, bestTarget)
		}
	}
}

// tapAllManaSources taps every untapped land and mana artifact on the
// seat's battlefield, crediting the appropriate mana pools.
//
// Lands use the engine's printed mana profile and typed pool.
//
// Artifacts: delegates to ApplyArtifactMana for each untapped, non-
// destructive-cost artifact (skips Lion's Eye Diamond). This ensures
// Sol Ring, Mana Crypt, Arcane Signet, Signets, Talismans, and all
// other mana rocks contribute to the available pool.
func tapAllManaSources(gs *gameengine.GameState, seat *gameengine.Seat) {
	var reserve *gameengine.Permanent
	if gs.Active == seat.Idx && gs.Phase == "main" {
		reserve = reservedCyclingLand(gs, seat)
	}
	// Pass 1: Tap lands. Filter lands wait for the last pass (#1280):
	// their filter is paid from mana the other sources make. Lands that
	// make fewer colours tap first (tape r17), so a dual land chooses the
	// colour the others leave uncovered.
	var filters []*gameengine.Permanent
	lands := make([]*gameengine.Permanent, 0, len(seat.Battlefield))
	for _, p := range seat.Battlefield {
		if p != nil && p.IsLand() && !p.Tapped {
			lands = append(lands, p)
		}
	}
	sort.SliceStable(lands, func(i, j int) bool {
		return gameengine.LandColorFlexibility(gs, lands[i]) < gameengine.LandColorFlexibility(gs, lands[j])
	})
	for _, p := range lands {
		if p == nil || !p.IsLand() || p.Tapped {
			continue
		}
		if p == reserve {
			continue
		}
		if gameengine.IsFilterLand(p.Card) && !gameengine.LandManaOverridden(gs, p) {
			filters = append(filters, p)
			continue
		}
		// Ride-along legality validator (r62 follow-up #1): a land tap is
		// an inline CR §605 mana-ability resolution that never touches
		// ActivateAbility — declare the mana_ability discriminator so the
		// now-unexempted §605 check covers it (and verifies the claim
		// behaviorally via the window's mana crediting). Nil-receiver
		// no-ops when the validator is off.
		legalityObs := gs.Legality.BeginActivation(gs, seat.Idx, p, -1, nil)
		// Speculative: unspent mana from this tap returns to the land
		// when the step ends rather than being lost (CR 106.4).
		if gameengine.SpeculativeManaTap(gs, seat, p, func() bool {
			return gameengine.TapLandForMana(gs, seat, p, nil)
		}) {
			if legalityObs != nil {
				legalityObs.SetNoStackReason("mana_ability")
				gs.Legality.FinishActivation(gs, legalityObs, nil)
			}
		} else if legalityObs != nil {
			gs.Legality.AbandonObservation(legalityObs)
		}
	}
	// Pass 2: Tap mana artifacts. Work on a snapshot of the battlefield
	// slice to tolerate sacrifice-as-cost artifacts (Treasure, Lotus
	// Petal) that remove themselves during ApplyArtifactMana.
	snapshot := make([]*gameengine.Permanent, len(seat.Battlefield))
	copy(snapshot, seat.Battlefield)
	for _, p := range snapshot {
		if p == nil || p.Tapped {
			continue
		}
		if !gameengine.IsArtifactOnly(p) {
			continue
		}
		if gameengine.ArtifactHasDestructiveCost(p) {
			continue
		}
		gameengine.SpeculativeManaTap(gs, seat, p, func() bool {
			_, ok := gameengine.ApplyArtifactMana(gs, seat, p)
			return ok
		})
	}
	// Pass 3: mana creatures (Llanowar Elves, Birds of Paradise, Elvish
	// Archdruid, ...) and other nonland, non-artifact permanents with a
	// free {T} mana ability. Unspent mana untaps them when the step ends,
	// so a creature whose mana wasn't needed can still attack.
	snapshot = make([]*gameengine.Permanent, len(seat.Battlefield))
	copy(snapshot, seat.Battlefield)
	for _, p := range snapshot {
		if p == nil || p.Tapped {
			continue
		}
		gameengine.SpeculativeManaTap(gs, seat, p, func() bool {
			return gameengine.TapNonlandManaSource(gs, seat, p)
		})
	}
	// Pass 4: filter lands (#1280). Filter when it gives a colour the hand
	// needs (Shadowmoor's {C} tap stays the undoable default otherwise),
	// or always for an Odyssey filter, which has no free ability. A filter
	// tap spends mana, so it is not speculative.
	for _, p := range filters {
		if p.Tapped {
			continue
		}
		free := gameengine.LandCanProduceColor(p.Card, "C") || landHasFreeColor(p.Card)
		if (!free || gameengine.FilterLandHelps(seat, p)) && gameengine.TapFilterLand(gs, seat, p) {
			continue
		}
		gameengine.SpeculativeManaTap(gs, seat, p, func() bool {
			return gameengine.TapLandForMana(gs, seat, p, nil)
		})
	}
}

// landHasFreeColor: the land makes some coloured mana with a free ability.
func landHasFreeColor(c *gameengine.Card) bool {
	for _, col := range []string{"W", "U", "B", "R", "G"} {
		if gameengine.LandCanProduceColor(c, col) {
			return true
		}
	}
	return false
}

// splitHalfHasTarget runs the castable list's target gates on the split
// card half currently on c.
func splitHalfHasTarget(gs *gameengine.GameState, seatIdx int, c *gameengine.Card) bool {
	if gameengine.CardHasCounterSpell(c) && !hasCounterableTarget(gs, seatIdx) {
		return false
	}
	if needsTargetCreature(c) && !hasTargetCreature(gs, seatIdx) {
		return false
	}
	return !(spellNeedsStackTarget(c) && len(gs.Stack) == 0)
}

// buildCastableList returns the subset of seat's hand that's affordable
// at current mana AND has legal targets (if the spell requires them).
// Filters to non-land cards only. Uses CalculateTotalCost to account for
// battlefield cost modifiers (Thalia, Trinisphere, etc.).
// runSuspendPass takes the §702.62b suspend special action for each suspend
// card in hand the seat can afford. Suspending exiles the card with N time
// counters (via the SuspendCard primitive) instead of casting it; the suspend
// cost is paid directly here (it is NOT the card's mana cost and does not go
// through the normal cast/stack pipeline). Bounded by the hand size since
// SuspendCard mutates the hand.
//
// Policy: suspend any affordable suspend card remaining in hand after the cast
// loop. This is strictly additive — these cards previously sat dead in hand
// (suspend-only cards like Lotus Bloom can't be hard-cast at all). The upkeep
// countdown + free-cast then resolve them on schedule.
func runSuspendPass(gs *gameengine.GameState, seatIdx int) {
	seat := gs.Seats[seatIdx]
	if seat == nil {
		return
	}
	for guard := 0; guard < len(seat.Hand)+1; guard++ {
		if !seatCanAct(seat) {
			return
		}
		gameengine.EnsureTypedPool(seat)
		available := seat.Mana.Total()

		var pick *gameengine.Card
		var pickN, pickCost int
		for _, c := range seat.Hand {
			if c == nil || !gameengine.HasSuspend(c) {
				continue
			}
			n, cost, ok := gameengine.SuspendParams(c)
			if !ok {
				continue
			}
			if cost > available {
				continue
			}
			pick, pickN, pickCost = c, n, cost
			break
		}
		if pick == nil {
			return
		}
		// Pay the suspend cost as a special-action cost (generic debit;
		// colored pips approximated as generic, consistent with the engine's
		// other optional-cost gates). A failed payment aborts the action.
		if !gameengine.PayGenericCost(gs, seat, pickCost, "suspend", "suspend", pick.DisplayName()) {
			return
		}
		gameengine.SuspendCard(gs, seatIdx, pick, pickN)
	}
}

func buildCastableList(gs *gameengine.GameState, seatIdx int) []*gameengine.Card {
	return buildCastableListWithPayment(gs, seatIdx, nil)
}

func buildCastableListWithPayment(gs *gameengine.GameState, seatIdx int, canPlan func(*gameengine.Card, int) bool) []*gameengine.Card {
	seat := gs.Seats[seatIdx]
	// r127 — an empty hand is NOT an empty set of castable spells. The
	// graveyard can offer flashback (CR §702.34a), and this early return
	// was one of the two reasons CastFlashback had no production caller.
	if len(seat.Hand) == 0 && len(seat.Graveyard) == 0 && len(gs.ZoneCastGrants) == 0 {
		return nil
	}
	// Ensure the typed pool is initialized and bridges any legacy
	// ManaPool integer mana. After this call seat.Mana.Total() is
	// authoritative (it includes any legacy ManaPool delta). We use
	// Mana.Total() as the single source of truth to avoid the double-
	// counting bug (seat.ManaPool + seat.Mana.Total() would count
	// typed mana twice because AddMana already syncs ManaPool to Total).
	gameengine.EnsureTypedPool(seat)
	availableMana := seat.Mana.Total()

	out := make([]*gameengine.Card, 0, len(seat.Hand))
	for _, c := range seat.Hand {
		if c == nil {
			continue
		}
		if isLand(c) {
			continue
		}
		// CR 709.3: a split card costs only the half it would be cast as.
		gameengine.RestoreSplitHalfCost(c)
		gameengine.ApplySplitHalfCost(gs, seatIdx, c)
		if gameengine.IsSplitCard(c) && !splitHalfHasTarget(gs, seatIdx, c) {
			// The affordable half has nothing to target: cast the other
			// half if the seat can pay for it.
			other := 0
			if c.SplitHalf == 1 {
				other = 1
			}
			if c.SplitHalf != gameengine.SplitHalfFused && gameengine.SplitHalfAffordable(gs, seatIdx, c, other) {
				gameengine.UseSplitHalf(c, other)
			}
		}
		// Rule of Law family (#1189): CastSpell would refuse it.
		if blocked, _ := gameengine.SpellCapBlocksCast(gs, seatIdx, c); blocked {
			continue
		}
		// CR §202.1a: cards with no mana cost cannot be cast from hand
		// via normal casting. Suspend-only cards (Profane Tutor, Ancestral
		// Vision) have CMC=0 but should only be cast via their suspend
		// triggered ability, not from hand.
		if hasNoManaCost(c) {
			// MDFC: front face may be unccastable (no mana cost / suspend)
			// but back face is a normal spell. Try back face.
			if c.IsMDFC() && c.BackFaceCMC > 0 {
				c.CastingBackFace = true
				backCost := gameengine.CalculateTotalCost(gs, c, seatIdx)
				c.CastingBackFace = false
				if backCost <= availableMana {
					c.CastingBackFace = true
					out = append(out, c)
					continue
				}
			}
			continue
		}
		c.CastingBackFace = false
		// r126 — CR §202.1a: the pool must be able to MATCH THE TYPE of
		// every coloured/colorless pip, not merely cover the total. The
		// quantity question stays with the `cost > availableMana` check
		// below, which uses the REDUCED total; pips are not reduced, so
		// they are read off the printed cost. See CanSupplyColoredPips.
		// Tape r18: counting lands the cast can re-tap for another
		// colour (CastSpell reroutes the float, float_reroute.go).
		if canPlan == nil && !gameengine.CanSupplyColoredPips(seat.Mana, c) &&
			(len(seat.Mana.Restricted) != 0 || !gameengine.CanRerouteFloatFor(gs, seat, c.ManaCostString)) {
			continue
		}
		// CR 601.2f: a printed additional cost (sacrifice / discard / life)
		// must be payable too; CastSpell refuses the cast otherwise.
		if !gameengine.CanPayMandatoryAdditionalCosts(gs, seatIdx, c) {
			continue
		}
		cost := gameengine.CalculateTotalCost(gs, c, seatIdx)
		// Spend-restricted mana (Castle Doom, Ancient Ziggurat) counts
		// only toward a spell it may pay for.
		availableForCard := availableMana
		if len(seat.Mana.Restricted) > 0 {
			availableForCard = gameengine.SpendableManaFor(seat.Mana, c)
		}
		if (canPlan == nil && cost > availableForCard) || (canPlan != nil && !canPlan(c, cost)) {
			// Front face too expensive — try back face if MDFC.
			if c.IsMDFC() && c.BackFaceCMC > 0 {
				c.CastingBackFace = true
				backCost := gameengine.CalculateTotalCost(gs, c, seatIdx)
				c.CastingBackFace = false
				if backCost <= availableMana {
					c.CastingBackFace = true
					out = append(out, c)
					continue
				}
			}
			continue
		}
		// Front face is affordable. For MDFCs, also check if back face is
		// affordable AND strategically preferable (non-creature back faces
		// like enchantments/sorceries are typically the "real" spell).
		if c.IsMDFC() && c.BackFaceCMC > 0 && c.BackFaceCMC <= availableMana {
			if mdfcPreferBackFace(c) {
				c.CastingBackFace = true
			}
		}
		// Target legality gate: counterspells require a spell on the stack
		// controlled by an opponent. During main phase (stack empty), they
		// can't be cast.
		if gameengine.CardHasCounterSpell(c) {
			if !hasCounterableTarget(gs, seatIdx) {
				continue
			}
		}
		// Targeted removal: if the spell has a Destroy/Exile/Bounce effect
		// targeting a creature/permanent, verify at least one legal target
		// exists on an opponent's battlefield.
		if needsTargetCreature(c) && !hasTargetCreature(gs, seatIdx) {
			continue
		}
		// #1274: a non-counterspell whose body targets a spell or ability
		// ("change the target of target spell" — Imp's Mischief; copy /
		// redirect / exile target spell) needs something on the stack. It
		// was offered, and cast, with an empty stack.
		if spellNeedsStackTarget(c) && len(gs.Stack) == 0 {
			continue
		}
		out = append(out, c)
	}
	out = append(out, flashbackCandidates(gs, seatIdx, availableMana)...)
	out = append(out, escapeCandidates(gs, seatIdx, availableMana)...)
	if canPlan == nil {
		out = append(out, exileGrantCandidates(gs, seatIdx, availableMana)...)
	}
	return out
}

// exileGrantCandidates offers the cards the seat may cast from exile
// under a ZoneCastGrant — impulse draw ("exile the top card … you may
// play it this turn"), "you may cast that card for as long as it remains
// exiled", hideaway (#1325). The grants were registered and expired
// unused: CastFromZone had no production caller, so the pilot never cast
// a single card from exile.
//
// Lands are left out: a "play" grant lets you play a land, which is the
// land-drop path, not a cast. Each candidate is marked CastingZoneGrant so
// the driver routes it to CastFromZone.
func exileGrantCandidates(gs *gameengine.GameState, seatIdx, availableMana int) []*gameengine.Card {
	// A card's own "you may cast this card from your graveyard" grant is
	// registered lazily by GetZoneCastGrant, so with no grant yet the early
	// return hid Gravecrawler in the graveyard from the cast pass.
	if len(gs.ZoneCastGrants) == 0 && !graveyardCreatureCastable(gs.Seats[seatIdx]) {
		return nil
	}
	seat := gs.Seats[seatIdx]
	var out []*gameengine.Card
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		// Graveyard grants too: "you may cast a creature spell from your
		// graveyard this turn" (Chainer), Lurrus, Kess, Yawgmoth's Will.
		// They were registered and never used: the driver only cast from
		// exile. A card already offered through its own flashback or
		// escape keeps that route.
		zones := []struct {
			name  string
			cards []*gameengine.Card
		}{{gameengine.ZoneExile, s.Exile}, {gameengine.ZoneGraveyard, s.Graveyard}}
		for _, z := range zones {
			for _, c := range z.cards {
				if c == nil {
					continue
				}
				if z.name == gameengine.ZoneGraveyard && (c.CastingFlashback || c.CastingEscape) {
					continue
				}
				c.CastingZoneGrant = false
				grant := gameengine.GetZoneCastGrant(gs, c)
				if grant == nil || !strings.EqualFold(grant.Zone, z.name) || isLand(c) || hasNoManaCost(c) && grant.ManaCost < 0 {
					continue
				}
				if blocked, _ := gameengine.SpellCapBlocksCast(gs, seatIdx, c); blocked {
					continue
				}
				if gameengine.CanCastFromZone(gs, seatIdx, c, z.name, []*gameengine.ZoneCastPermission{grant}) == nil {
					continue
				}
				cost := grant.ManaCost
				if cost < 0 {
					cost = gameengine.CalculateTotalCost(gs, c, seatIdx)
					if !grant.SpendAnyColor && !gameengine.CanSupplyColoredPips(seat.Mana, c) {
						continue
					}
				}
				if cost > availableMana {
					continue
				}
				if gameengine.CardHasCounterSpell(c) && !hasCounterableTarget(gs, seatIdx) {
					continue
				}
				if needsTargetCreature(c) && !hasTargetCreature(gs, seatIdx) {
					continue
				}
				c.CastingZoneGrant = true
				out = append(out, c)
			}
		}
	}
	return out
}

func cardInAnyGraveyard(gs *gameengine.GameState, c *gameengine.Card) bool {
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, g := range s.Graveyard {
			if g == c {
				return true
			}
		}
	}
	return false
}

func cardInAnyExile(gs *gameengine.GameState, c *gameengine.Card) bool {
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, e := range s.Exile {
			if e == c {
				return true
			}
		}
	}
	return false
}

// escapeCandidates enumerates the seat's own graveyard for cards
// castable via escape — CR §702.138a: "You may cast this card from your
// graveyard by paying [cost] rather than paying its mana cost. Casting
// a spell using its escape ability follows the rules for paying
// alternative costs in rules 601.2b and 601.2f-h."
//
// r132 — the same shape as r127's flashback gap and found the same way:
// CastWithEscape is fully built (cost resolution, the exile payment,
// the escaped marker, Drannith suppression) and had ZERO production
// callers, because buildCastableList walked seat.Hand only. Escape
// appears in 194 of 1,758 live decks.
//
// The one thing escape has that flashback does not is an ADDITIONAL
// cost paid from the same zone the spell is cast from: "exile N other
// cards from your graveyard". So a candidate needs N+1 cards in the
// graveyard — itself plus N to exile — and that is checked here rather
// than discovered as a failure inside the cast.
func escapeCandidates(gs *gameengine.GameState, seatIdx, availableMana int) []*gameengine.Card {
	seat := gs.Seats[seatIdx]
	var out []*gameengine.Card
	for _, c := range seat.Graveyard {
		if c == nil {
			continue
		}
		c.CastingEscape = false
		// A card already offered as a flashback cast must not also be
		// offered as an escape cast: the driver routes on the first
		// marker it sees and the second would be left set.
		if c.CastingFlashback || isLand(c) || !gameengine.HasEscape(c) {
			continue
		}
		if blocked, _ := gameengine.SpellCapBlocksCast(gs, seatIdx, c); blocked {
			continue
		}
		cost := gameengine.EscapeCost(c)
		if cost <= 0 || cost > availableMana {
			continue
		}
		// §202.1a applies to an alternative cost too (r128). An escape
		// cost the parser never captured reads as "do not judge".
		if cs, ok := gameengine.KeywordCostString(c, "escape"); ok {
			if !gameengine.CanSupplyColoredPipsForCost(seat.Mana, cs) {
				continue
			}
		}
		// The exile payment comes out of the same graveyard, so it has
		// to be affordable in CARDS as well as in mana.
		if len(escapeExileTargets(seat, c, gameengine.EscapeExileCount(c))) < gameengine.EscapeExileCount(c) {
			continue
		}
		c.CastingEscape = true
		out = append(out, c)
	}
	return out
}

// escapeExileTargets picks the N other graveyard cards to exile as part
// of an escape cost. Returns fewer than n only when the graveyard cannot
// pay, which the caller treats as "not castable".
//
// Policy, deliberately minimal and stated rather than hidden: it prefers
// cards that are NOT themselves recursion (escape / flashback), because
// exiling your own escape fodder to pay for an escape is strictly worse
// than exiling an inert card, and falls back to any other card when
// there are not enough inert ones. Anything cleverer is Hat policy and
// belongs in a round of its own.
func escapeExileTargets(seat *gameengine.Seat, self *gameengine.Card, n int) []*gameengine.Card {
	if n <= 0 {
		return nil
	}
	var inert, recursive []*gameengine.Card
	for _, c := range seat.Graveyard {
		if c == nil || c == self {
			continue
		}
		if gameengine.HasEscape(c) || gameengine.HasFlashback(c) {
			recursive = append(recursive, c)
			continue
		}
		inert = append(inert, c)
	}
	picked := inert
	if len(picked) > n {
		picked = picked[:n]
	}
	for i := 0; len(picked) < n && i < len(recursive); i++ {
		picked = append(picked, recursive[i])
	}
	return picked
}

// flashbackCandidates enumerates the seat's own graveyard for cards
// castable via flashback (CR §702.34a; §118.9 — an alternative cost is
// one the controller "may pay rather than paying the spell's mana
// cost").
//
// r127 — THE DRIVER WAS THE MISSING PIECE, NOT THE MECHANIC.
// CastFlashback is fully built: it checks intrinsic flashback, per-card
// grants (Snapcaster) and graveyard-wide grants (Lier), resolves the
// cost, and exiles on resolve. It had ZERO production callers, because
// buildCastableList walks seat.Hand only. Flashback appears in 760 of
// 1,758 live decks — the largest single reachability gap measured, and
// 28 of 34 Cast* entry points are in the same position.
//
// Each candidate is marked with the transient CastingFlashback so the
// driver routes it to CastFlashback rather than CastSpell; the marker is
// cleared on every pass so a card that stops qualifying is not left set.
func flashbackCandidates(gs *gameengine.GameState, seatIdx, availableMana int) []*gameengine.Card {
	seat := gs.Seats[seatIdx]
	var out []*gameengine.Card
	for _, c := range seat.Graveyard {
		if c == nil {
			continue
		}
		c.CastingFlashback = false
		if blocked, _ := gameengine.SpellCapBlocksCast(gs, seatIdx, c); blocked {
			continue
		}
		if isLand(c) || !gameengine.HasFlashback(c) {
			// Grants (Snapcaster / Lier) are CastFlashback's business;
			// offering only the intrinsic keyword keeps r127 to one
			// reachability fix rather than also changing what grants do.
			continue
		}
		cost := gameengine.FlashbackCost(c)
		if cost < 0 || cost > availableMana {
			continue
		}
		// §202.1a — an alternative cost must be payable IN TYPE too.
		if !gameengine.CanSupplyColoredPips(seat.Mana, c) {
			continue
		}
		c.CastingFlashback = true
		out = append(out, c)
	}
	return out
}

// hasCounterableTarget returns true if the stack contains a spell
// controlled by an opponent of seatIdx.
func hasCounterableTarget(gs *gameengine.GameState, seatIdx int) bool {
	for _, si := range gs.Stack {
		if si != nil && !si.Countered && si.Controller != seatIdx {
			return true
		}
	}
	return false
}

// needsTargetCreature returns true if the card has a targeted
// Destroy/Exile effect that requires a creature on an opponent's
// battlefield. We detect this via the per_card registry (cards with
// OnResolve handlers that target creatures) or via AST spell effects.
func needsTargetCreature(c *gameengine.Card) bool {
	if c == nil || c.AST == nil {
		return false
	}
	for _, ab := range c.AST.Abilities {
		a, ok := ab.(*gameast.Activated)
		if !ok || a.Effect == nil {
			continue
		}
		if needsCreatureTarget(a.Effect) {
			return true
		}
	}
	return false
}

// needsCreatureTarget walks an effect tree looking for Destroy/Exile/Fight
// effects that target creatures specifically.
func needsCreatureTarget(e gameast.Effect) bool {
	if e == nil {
		return false
	}
	switch eff := e.(type) {
	case *gameast.Destroy:
		return filterTargetsCreature(eff.Target)
	case *gameast.Exile:
		return filterTargetsCreature(eff.Target)
	case *gameast.Fight:
		return true
	case *gameast.Sequence:
		for _, sub := range eff.Items {
			if needsCreatureTarget(sub) {
				return true
			}
		}
	}
	return false
}

// filterTargetsCreature returns true if a filter specifies "creature"
// as its base type (targeted creature removal).
func filterTargetsCreature(f gameast.Filter) bool {
	if f.Base == "" {
		return false
	}
	base := f.Base
	return base == "creature" || base == "target_creature"
}

// hasTargetCreature returns true if any opponent controls at least one
// creature on the battlefield.
func hasTargetCreature(gs *gameengine.GameState, seatIdx int) bool {
	for i, s := range gs.Seats {
		if i == seatIdx || s == nil {
			continue
		}
		for _, p := range s.Battlefield {
			if p != nil && p.IsCreature() {
				return true
			}
		}
	}
	return false
}

// tryPlayLand asks the Hat for a land; if it provides one that's in
// hand, moves it to the battlefield.
// tryPlayLand attempts one land drop for the seat. Returns true iff a land
// was actually played (false when the seat has no land in hand, the hat
// declines, or removal fails) so the caller's allowance loop can stop.
func tryPlayLand(gs *gameengine.GameState, seatIdx int) bool {
	seat := gs.Seats[seatIdx]
	lands := make([]*gameengine.Card, 0)
	for _, c := range seat.Hand {
		if c != nil && isLand(c) {
			lands = append(lands, c)
		}
	}
	// Lands a permanent lets the seat play from the top of its library or
	// its graveyard (Courser of Kruphix, Crucible of Worlds; CR 305.2).
	var fromZone map[*gameengine.Card]*[]*gameengine.Card
	if len(seat.Library) > 0 && gameengine.LandPlayableFromZone(gs, seatIdx, seat.Library[0], "library") {
		fromZone = map[*gameengine.Card]*[]*gameengine.Card{seat.Library[0]: &seat.Library}
		lands = append(lands, seat.Library[0])
	}
	if graveyardHasLand(seat) && gameengine.LandPlayZonePermission(gs, seatIdx, "graveyard") {
		for _, c := range seat.Graveyard {
			if c != nil && isLand(c) {
				if fromZone == nil {
					fromZone = map[*gameengine.Card]*[]*gameengine.Card{}
				}
				fromZone[c] = &seat.Graveyard
				lands = append(lands, c)
			}
		}
	}
	if len(lands) == 0 {
		return false
	}
	var chosen *gameengine.Card
	if seat.Hat != nil {
		chosen = seat.Hat.ChooseLandToPlay(gs, seatIdx, lands)
	}
	if chosen == nil {
		return false
	}
	if from, ok := fromZone[chosen]; ok {
		return putLandOntoBattlefieldFrom(gs, seatIdx, chosen, from)
	}
	return putLandOntoBattlefield(gs, seatIdx, chosen)
}

func graveyardHasLand(seat *gameengine.Seat) bool {
	for _, c := range seat.Graveyard {
		if c != nil && isLand(c) {
			return true
		}
	}
	return false
}

// PlayLandFromHand plays card from seatIdx's hand as the seat's land drop
// (CR 305.1): it needs an unused land drop this turn and the land in hand,
// then runs the same battlefield entry the hat-driven land play uses. A
// scripted caller (the rules-board harness, internal/masbench) names the
// land instead of asking the hat. Timing (a main phase of the seat's own
// turn with an empty stack, CR 305.1) is the caller's.
func PlayLandFromHand(gs *gameengine.GameState, seatIdx int, card *gameengine.Card) bool {
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) || card == nil || !isLand(card) {
		return false
	}
	if !canPlayAnotherLand(gs, seatIdx) {
		return false
	}
	return putLandOntoBattlefield(gs, seatIdx, card)
}

// PlayLandFromZone plays card as the seat's land for the turn from its
// graveyard or the top of its library, when a permanent it controls allows
// that (gameengine.LandPlayableFromZone; Crucible of Worlds, Courser of
// Kruphix). The hand goes through PlayLandFromHand.
func PlayLandFromZone(gs *gameengine.GameState, seatIdx int, card *gameengine.Card, zone string) bool {
	if zone == "hand" || zone == "" {
		return PlayLandFromHand(gs, seatIdx, card)
	}
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) || card == nil || !isLand(card) {
		return false
	}
	if !gameengine.LandPlayableFromZone(gs, seatIdx, card, zone) || !canPlayAnotherLand(gs, seatIdx) {
		return false
	}
	seat := gs.Seats[seatIdx]
	from := &seat.Graveyard
	if zone == "library" {
		from = &seat.Library
	}
	return putLandOntoBattlefieldFrom(gs, seatIdx, card, from)
}

// SetLandsPlayedThisTurn sets how many lands the seat has played this turn,
// for a harness that starts a game in the middle of a turn.
func SetLandsPlayedThisTurn(gs *gameengine.GameState, seatIdx, n int) {
	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	if n <= 0 {
		delete(gs.Flags, playedLandKey(seatIdx))
		return
	}
	gs.Flags[playedLandKey(seatIdx)] = n
}

// putLandOntoBattlefield moves chosen from the seat's hand onto the
// battlefield as its land play.
func putLandOntoBattlefield(gs *gameengine.GameState, seatIdx int, chosen *gameengine.Card) bool {
	return putLandOntoBattlefieldFrom(gs, seatIdx, chosen, &gs.Seats[seatIdx].Hand)
}

// putLandOntoBattlefieldFrom is putLandOntoBattlefield taking the card
// from the given zone (hand, graveyard, library).
func putLandOntoBattlefieldFrom(gs *gameengine.GameState, seatIdx int, chosen *gameengine.Card, from *[]*gameengine.Card) bool {
	seat := gs.Seats[seatIdx]
	if !removeCard(from, chosen) {
		return false
	}

	// MDFC / split-type face cleanup at battlefield entry. Two leak shapes
	// the deckparser's combined-type_line parse produces:
	//   - Forward MDFC ("Fell the Profane // Fell Mire", spell/land):
	//     Types=["sorcery","//","land","swamp"]. Need to swap to back-face
	//     land identity (Name/Types/CMC/TypeLine) so the front-face
	//     instant/sorcery doesn't ride onto the battlefield.
	//   - Reverse MDFC ("Midgar, City of Mako // Reactor Raid", land/spell;
	//     the FF land cycle): Types=["land","//","sorcery"]. Front-face
	//     land identity is correct as-is, but the leaked "//"+"sorcery"
	//     tokens still need to be stripped.
	// EnsureBattlefieldFrontFace composes the forward swap +
	// reverse-strip + vanilla no-op in the right order. Pre-fix, this
	// site only handled the forward case (gated by MDFCBackFaceIsLand)
	// and 339 reverse-MDFC violations leaked through to Feynman's
	// permanent_types invariant.
	// CR 712.12: a modal DFC played as a land enters with a land face up.
	// A land/land one (the Pathways) is played with the face its player
	// chooses; a spell // land or creature // land one with its back face.
	// (EnsureBattlefieldFrontFace no longer turns a permanent front face
	// over, so the swap to the land face is made here.)
	switch {
	case gameengine.ModalLandFaces(chosen):
		if gameengine.ChooseModalLandFace(gs, seatIdx, chosen) == 0 {
			gameengine.UseModalFrontLandFace(chosen)
		} else {
			gameengine.SwapToBackFace(chosen)
			gameengine.EnsureBattlefieldFrontFace(chosen)
		}
	case chosen.IsMDFC() && !gameengine.MDFCFrontFaceIsLand(chosen) && gameengine.MDFCBackFaceIsLand(chosen):
		gameengine.SwapToBackFace(chosen)
		gameengine.EnsureBattlefieldFrontFace(chosen)
	default:
		gameengine.EnsureBattlefieldFrontFace(chosen)
	}

	if !containsType(chosen.Types, "land") {
		chosen.Types = append(chosen.Types, "land")
	}
	perm := &gameengine.Permanent{
		Card:       chosen,
		Controller: seatIdx,
		Owner:      seatIdx,
		Timestamp:  gs.NextTimestamp(),
		Counters:   map[string]int{},
		Flags:      map[string]int{},
	}

	// Check for "enters the battlefield tapped" — three detection paths:
	//
	//   1. "etb_tapped" type tag (set by AST/extensions if present).
	//   2. Oracle text contains "enters tapped" / "enters the battlefield
	//      tapped" — covers the 584 lands with unconditional ETB-tapped
	//      text that don't have per-card handlers (guildgates, tap-duals,
	//      refuges, tri-lands, etc.).
	//   3. Per-card ETB handlers (shocklands, Bojuka Bog) fire below and
	//      may set Tapped=true conditionally.
	//
	// Path 2 intentionally does NOT handle conditional enters-tapped
	// ("unless you control a Plains or Island") — those need per-card
	// handlers that inspect the battlefield. The substring match is safe
	// here because unconditional ETB-tapped text always starts with
	// "~ enters tapped" or "~ enters the battlefield tapped" as its own
	// sentence, and conditional variants contain "unless" or "pay" which
	// bypass this gate.
	entryPayment := gameengine.EntryLifePaymentCost(chosen) > 0
	if !entryPayment && (containsType(chosen.Types, "etb_tapped") || oracleIndicatesETBTapped(chosen)) {
		perm.Tapped = true
	}

	if entryPayment {
		defer gameengine.EndTriggerBatch(gs, gameengine.BeginTriggerBatch(gs))
	}
	seat.Battlefield = append(seat.Battlefield, perm)
	setPlayedLand(gs, seatIdx)
	if entryPayment {
		gameengine.ApplyEntryLifePayment(gs, perm)
	}
	gs.LogEvent(gameengine.Event{
		Kind:   "play_land",
		Seat:   seatIdx,
		Source: chosen.DisplayName(),
		Details: map[string]interface{}{
			"rule":   "305.1",
			"tapped": perm.Tapped,
		},
	})

	// Route the land through the SAME battlefield-entry pattern every
	// other entry path uses (stack-cast, reanimate, token-mint, blink,
	// tutor-to-battlefield — see resolve.go placeTutoredCard): register
	// the land's replacement effects, then fire the full ETB dispatcher
	// cascade. Pre-r62 this site hand-rolled a ~15% subset of the
	// cascade (bare InvokeETBHook + an unbatched permanent_etb), so a
	// land played from hand never reached
	// RegisterContinuousEffectsForPermanent / ApplyStaticETBCounters /
	// self-AST ETB triggers / fireObserverETBTriggers — an Urborg,
	// Tomb of Yawgmoth (named layer dispatch, layers.go) was silently
	// inert on the most common land-entry path in every simulated game,
	// the exact bug class PR #999 closed for the non-cast entry paths.
	// The dispatcher subsumes both removed calls: it invokes the
	// per-card ETB hook and fires "permanent_etb" itself, inside a
	// §603.3b trigger batch.
	gameengine.RegisterReplacementsForPermanent(gs, perm)
	gameengine.FirePermanentETBTriggers(gs, perm)
	// "Whenever an opponent plays a land" (Burgeoning) — the land play
	// itself, not any entering land (CR 305.1).
	gameengine.FireLandPlayedTriggers(gs, seatIdx, perm)
	return true
}

// highUrgencyCommanderInZone returns true if the seat's hat is a
// YggdrasilHat AND any commander currently in the command zone scores
// ≥0.7 on commander urgency. Used to gate the in-loop commander retry
// — for low-urgency commanders we keep the original behavior (one
// pre-loop attempt + one post-loop retry).
func highUrgencyCommanderInZone(seat *gameengine.Seat) bool {
	if seat == nil || seat.Hat == nil || len(seat.CommanderNames) == 0 {
		return false
	}
	yh, ok := seat.Hat.(*hat.YggdrasilHat)
	if !ok {
		return false
	}
	for _, name := range seat.CommanderNames {
		if yh.CommanderUrgency(name) >= 0.7 {
			return true
		}
	}
	return false
}

// tryCastCommander asks the Hat if it wants to cast the commander at
// current mana, and if yes invokes CastCommanderFromCommandZone.
//
// Retry flow:
//   - runMainPhase calls this once BEFORE the hand-cast loop (line ~707).
//   - For high-urgency commanders (Voltron, combo, tribal — see
//     hat.YggdrasilHat.CommanderUrgency), runMainPhase ALSO calls this
//     after every successful in-loop cast so a ramp spell that just
//     resolved can immediately fund the commander.
//   - Finally, runMainPhase calls this once AFTER the loop (line ~775)
//     as a backstop for the low-urgency case and for high-urgency decks
//     that didn't ramp this turn.
//
// For MDFC commanders whose back face is a non-creature spell (Esika /
// The Prismatic Bridge, Jadzi / Journey to the Oracle), prefer the back
// face when affordable — those decks are built around the back face,
// and the front-face creature is the budget option. Without this, the
// AI always cast the front face and Bridge never deployed, dropping
// Esika win rate to ~9%.
//
// Iteration is keyed off seat.CommanderNames (the canonical full-DFC
// oracle name set by SetupCommanderGame) rather than card.DisplayName(),
// because a back-face cast mutates Card.Name in place. After the cast
// resolves and the commander dies, the Card returns to the command
// zone with its name still set to the back face — looking up by
// DisplayName() would then miss the original commander.
func tryCastCommander(gs *gameengine.GameState, seatIdx int) {
	seat := gs.Seats[seatIdx]
	if len(seat.CommandZone) == 0 {
		return
	}
	// Snapshot CommanderNames + CommandZone since the cast can mutate both.
	cmdrNames := append([]string(nil), seat.CommanderNames...)
	for _, name := range cmdrNames {
		var cmdr *gameengine.Card
		for _, c := range seat.CommandZone {
			if c == nil {
				continue
			}
			if c.DisplayName() == name || gameengine.DFCCardMatchesName(c, name) {
				cmdr = c
				break
			}
		}
		if cmdr == nil {
			continue
		}
		// Front-face cost is the default. Determine whether the back face
		// would be the strategically better cast — and only flip if it's
		// also affordable, so we don't refuse to cast Esika just because
		// Bridge's 6-mana cost isn't met yet.
		frontCMC := gameengine.ManaCostOf(cmdr)
		tax := seat.CommanderTax[name]
		gameengine.EnsureTypedPool(seat)
		cmdrAvailMana := seat.Mana.Total()

		castBackFace := false
		baseCMC := frontCMC
		if cmdr.IsMDFC() && cmdr.BackFaceCMC > 0 && mdfcPreferBackFace(cmdr) {
			backTotal := cmdr.BackFaceCMC + 2*tax
			if backTotal <= cmdrAvailMana {
				castBackFace = true
				baseCMC = cmdr.BackFaceCMC
			}
		}
		totalCost := gameengine.CommanderCastCostWithModifiers(gs, seatIdx, cmdr, baseCMC, tax)
		if totalCost > cmdrAvailMana {
			continue
		}
		if seat.Hat == nil {
			continue
		}
		if !seat.Hat.ShouldCastCommander(gs, seatIdx, name, tax) {
			continue
		}
		// Stamp the transient back-face flag the resolve path reads in
		// stack.go (resolvePermanentSpellETB) — it swaps Name/Types/CMC
		// to the back face there. Cleared in either branch on failure
		// so a stale flip can't leak.
		cmdr.CastingBackFace = castBackFace
		if err := gameengine.CastCommanderFromCommandZone(gs, seatIdx, name, baseCMC); err != nil {
			cmdr.CastingBackFace = false
			// The hat chose to cast it and the cast was refused: say why
			// (tape r17: "CMDR-CAST decision=cast" repeated with no cast).
			gs.LogEvent(gameengine.Event{Kind: "commander_cast_failed", Seat: seatIdx, Source: name,
				Details: map[string]interface{}{"reason": err.Error(), "cost": totalCost, "pool": cmdrAvailMana}})
			continue
		}
		// CastCommanderFromCommandZone PUSHES the commander spell and
		// returns — its documented contract is "the caller drives the
		// stack resolution via PriorityRound + ResolveStackTop"
		// (commander.go). Pre-r62 this site only ran SBAs, so the
		// commander spell squatted unresolved on the stack while the
		// main-phase loop kept casting: every later cast that turn
		// announced with an item already on the stack (CR §117.1a/§307.1
		// sequencing violations — the legality validator's 302-hit
		// mid-stack cluster, see legality-validator-r62 report), later
		// spells LIFO-resolved BEFORE the commander, and the commander
		// only resolved as a bystander of the next cast's drain. Mirror
		// CastSpell's own tail: open the §117.3c response window, then
		// drain.
		gameengine.PriorityRound(gs)
		gameengine.DrainStack(gs)
		gameengine.StateBasedActions(gs)
	}
}

// containsType is a lowercase-aware membership test.
func containsType(types []string, t string) bool {
	for _, x := range types {
		if x == t {
			return true
		}
	}
	return false
}

// isLand checks the card's Types for "land". We no longer use the AST
// heuristic (pure {T}: AddMana ability) because it misclassifies mana
// artifacts like Sol Ring, Mana Crypt, and Arcane Signet as "lands,"
// causing them to be filtered out of the castable list and never cast.
// Lands are identified ONLY by having "land" in their type line.
func isLand(c *gameengine.Card) bool {
	if c == nil {
		return false
	}
	return containsType(c.Types, "land")
}

// hasNoManaCost detects cards with no printed mana cost that cannot be
// cast from hand via normal casting rules (CR §202.1a). These are cards
// like Profane Tutor (suspend-only), Ancestral Vision, Evermind, etc.
// A card with a cost of {0} (Ornithopter, Memnite) HAS a mana cost
// and can be cast normally. We detect "no mana cost" as: CMC=0, no
// cost:N type tag, not an artifact/creature with 0-cost (those are
// legitimate free spells).
// mdfcPreferBackFace returns true when an MDFC's back face is the
// strategically better cast. Heuristic: if the front face is a creature
// and the back face is an enchantment, sorcery, or artifact, prefer the
// back face (Bridge, Journey to the Oracle, etc.). For creature//creature
// MDFCs, prefer front face (already the default).
func mdfcPreferBackFace(c *gameengine.Card) bool {
	if c == nil || !c.IsMDFC() {
		return false
	}
	frontIsCreature := containsType(c.Types, "creature")
	backIsNonCreature := !containsType(c.BackFaceTypes, "creature")
	return frontIsCreature && backIsNonCreature
}

func hasNoManaCost(c *gameengine.Card) bool {
	if c == nil {
		return false
	}
	if c.CMC > 0 {
		return false
	}
	for _, t := range c.Types {
		if strings.HasPrefix(t, "cost:") {
			return false
		}
	}
	// Zero-CMC permanents (artifacts, creatures) are legitimate free
	// spells: Ornithopter, Memnite, Mox Amber, etc.
	if containsType(c.Types, "artifact") || containsType(c.Types, "creature") ||
		containsType(c.Types, "enchantment") || containsType(c.Types, "planeswalker") {
		return false
	}
	// Instants/sorceries with no mana cost and no cost tag are
	// suspend-only or similar — cannot be cast from hand.
	if containsType(c.Types, "instant") || containsType(c.Types, "sorcery") {
		return true
	}
	return false
}

// removeCard removes c from slice by pointer identity.
func removeCard(slice *[]*gameengine.Card, c *gameengine.Card) bool {
	s := *slice
	for i, x := range s {
		if x == c {
			*slice = append(s[:i], s[i+1:]...)
			return true
		}
	}
	return false
}

// played_land_this_turn flag lives in gs.Flags so concurrent games
// are isolated (each game has its own GameState).
func playedLandKey(seatIdx int) string {
	return fmt.Sprintf("played_land_s%d", seatIdx)
}

func playedLandThisTurn(gs *gameengine.GameState, seatIdx int) bool {
	if gs.Flags == nil {
		return false
	}
	return gs.Flags[playedLandKey(seatIdx)] > 0
}

// landsPlayedThisTurn returns the COUNT of lands the seat has played this
// turn (the played-land flag is a count, not a boolean, so the extra-land-
// drop allowance below can be honored — CR §305.2 / §116.2a).
func landsPlayedThisTurn(gs *gameengine.GameState, seatIdx int) int {
	if gs.Flags == nil {
		return 0
	}
	return gs.Flags[playedLandKey(seatIdx)]
}

// landDropAllowance is the number of lands the seat may play this turn:
// the base 1 (CR §305.2) plus continuous "play an additional land"
// permissions (extra_land_drops — Dryad of the Ilysian Grove, The Gitrog
// Monster, Aesi, … stamped by their ETB handlers while they remain on the
// battlefield) plus one-shot "additional land this turn" grants
// (extra_land_drops_oneshot — Explore / Summer Bloom-style resolved
// effects, reset at the seat's turn start so they don't leak across
// turns). Pre-r63 the extra_land_drops flag was written by ~8 sources but
// NEVER consumed (the land-play gate used a boolean played-land flag), so
// Exploration/Azusa/Dryad/Gitrog extra drops were silently ignored on the
// only land-play path in the engine.
func landDropAllowance(gs *gameengine.GameState, seatIdx int) int {
	allow := 1
	if seatIdx >= 0 && seatIdx < len(gs.Seats) {
		if s := gs.Seats[seatIdx]; s != nil && s.Flags != nil {
			allow += s.Flags["extra_land_drops"]
			allow += s.Flags["extra_land_drops_oneshot"]
		}
		// "You may play an additional land on each of your turns" while
		// the permanent is on the battlefield (extra_land_drops.go).
		allow += gameengine.StaticExtraLandDrops(gs, seatIdx)
	}
	return allow
}

// canPlayAnotherLand reports whether the seat is still under its land-drop
// allowance for the turn.
func canPlayAnotherLand(gs *gameengine.GameState, seatIdx int) bool {
	return landsPlayedThisTurn(gs, seatIdx) < landDropAllowance(gs, seatIdx)
}

func setPlayedLand(gs *gameengine.GameState, seatIdx int) {
	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	// Count, not boolean — the extra-land-drop allowance compares against it.
	gs.Flags[playedLandKey(seatIdx)]++
}

func clearPlayedLand(gs *gameengine.GameState, seatIdx int) {
	if gs.Flags != nil {
		delete(gs.Flags, playedLandKey(seatIdx))
	}
}

// clearOneShotLandDrops expires the per-turn "additional land this turn"
// bucket at the seat's turn start. Continuous grants (extra_land_drops)
// persist — they are re-stamped/maintained by the granting permanents.
func clearOneShotLandDrops(gs *gameengine.GameState, seatIdx int) {
	if seatIdx >= 0 && seatIdx < len(gs.Seats) {
		if s := gs.Seats[seatIdx]; s != nil && s.Flags != nil {
			delete(s.Flags, "extra_land_drops_oneshot")
		}
	}
}

// nonActiveInstantWindowsDisabled is an A/B toggle (default false = fix ON).
// When true, runInstantPriorityAPNAP only opens a window for the active
// player — the pre-r63 behavior. Used by the empirical harness to measure
// the interaction delta the fix produces. Production never sets it. It can
// also be forced on via HEXDEK_DISABLE_NONACTIVE_WINDOWS=1 for A/B timing.
var nonActiveInstantWindowsDisabled = os.Getenv("HEXDEK_DISABLE_NONACTIVE_WINDOWS") == "1"

// metricNonActiveInstantActs counts how many times a NON-ACTIVE seat actually
// cast a spell or activated an ability during an APNAP instant-speed window
// (i.e. on an opponent's turn). metricNonActiveWindowsOffered counts how many
// such windows were offered to a seat that had an affordable instant-speed
// play. Both are process-global atomics read by the empirical A/B test. They
// are pure instrumentation — nothing in the game logic reads them.
var (
	metricNonActiveInstantActs    int64
	metricNonActiveWindowsOffered int64
)

// runInstantPriorityAPNAP opens an instant-speed priority window in APNAP
// order (CR §405.3 / §117.1): the active player first, then each non-active
// player in turn order. It loops until a full pass in which no seat takes an
// action (CR §117.4), bounded by maxPriorityRounds.
//
// Before r63 the turn driver only ever called runInstantPriority(gs, active)
// at the upkeep/draw/end-step windows, so NON-active players never received a
// window when the stack was empty — they could only ever REACT to an object an
// opponent put on the stack (via gameengine.PriorityRound). That made the AI
// unable to cast end-of-turn removal, hold up instant-speed interaction on an
// opponent's turn, or flash in a blocker proactively — the structural half of
// "the hats are not fully interacting on the stack." This wrapper closes that
// gap at every driver-controlled empty-stack window.
//
// The per-seat hasAffordableInstantPlay gate inside runInstantPriority keeps
// the added windows cheap: a seat with no affordable instant-speed play
// returns immediately without tapping anything.
func runInstantPriorityAPNAP(gs *gameengine.GameState, active int) {
	if gs == nil || active < 0 || active >= len(gs.Seats) {
		return
	}
	// Active player always gets the window (pre-r63 behavior, preserved).
	runInstantPriority(gs, active)
	if nonActiveInstantWindowsDisabled || gs.CheckEnd() {
		return
	}
	// APNAP: offer to each non-active player, looping until a full pass with
	// no action (someone acting can change a later seat's decision, so we
	// re-poll all of them — bounded to avoid pathological ping-pong).
	const maxPriorityRounds = 4
	for round := 0; round < maxPriorityRounds; round++ {
		anyActed := false
		for _, opp := range gs.Opponents(active) {
			if gs.CheckEnd() {
				return
			}
			seat := gs.Seats[opp]
			if !seatCanAct(seat) || seat.Hat == nil {
				continue
			}
			if !hasAffordableInstantPlay(gs, opp) {
				continue
			}
			atomic.AddInt64(&metricNonActiveWindowsOffered, 1)
			if runInstantPriority(gs, opp) {
				atomic.AddInt64(&metricNonActiveInstantActs, 1)
				anyActed = true
			}
		}
		// The active player may now want to respond to whatever the opponents
		// just did (CR §117.3c — they regain priority). Re-offer once per round.
		if anyActed {
			runInstantPriority(gs, active)
		} else {
			break
		}
	}
}

// runInstantPriority gives a player a chance to activate instant-speed
// abilities and cast instants/flash spells during any step where players
// receive priority (upkeep, draw, end step, etc.). Uses the current
// gs.Phase/gs.Step to determine timing legality — sorcery-speed abilities are
// automatically excluded by buildActivationOptions. Returns true iff the seat
// took at least one action (so APNAP polling knows whether to re-poll).
func runInstantPriority(gs *gameengine.GameState, seatIdx int) bool {
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return false
	}
	seat := gs.Seats[seatIdx]
	if !seatCanAct(seat) || seat.Hat == nil {
		return false
	}

	// Defer discretionary pre-main actions when the pilot has a planned
	// opening play. Reactive priority on an opponent's spell is separate.
	if gs.Active == seatIdx && gs.Phase == "beginning" {
		if policy, ok := seat.Hat.(interface {
			ReserveOpeningMana(*gameengine.GameState, int) bool
		}); ok && policy.ReserveOpeningMana(gs, seatIdx) {
			return false
		}
	}

	// Lazy mana-tap: only tap the whole mana base if the hat plausibly has
	// an instant-speed play. Without this gate, tapAllManaSources floats all
	// the seat's mana at every priority window (upkeep/draw/end-step/etc.);
	// when the hat has nothing to do the lands stay tapped through every
	// opponent's turn, so the AI can never hold up instant-speed interaction.
	// A false "yes" merely taps as before (status quo); we lean toward true
	// when uncertain, so we never skip a window the hat actually wanted.
	if !hasAffordableInstantPlay(gs, seatIdx) {
		return false
	}

	tapAllManaSources(gs, seat)

	actedAny := false
	const maxUpkeepActions = 3
	for i := 0; i < maxUpkeepActions; i++ {
		if gs.CheckEnd() || !seatCanAct(seat) {
			return actedAny
		}

		acted := false

		// Instant-speed activated abilities (non-sorcery, non-mana).
		options := buildActivationOptions(gs, seatIdx, gs.Phase)
		if len(options) > 0 {
			chosen := seat.Hat.ChooseActivation(gs, seatIdx, options)
			if chosen != nil {
				err := gameengine.ActivateAbility(gs, seatIdx, chosen.Permanent, chosen.Ability, nil)
				if err == nil {
					acted = true
					gameengine.StateBasedActions(gs)
					drainStack(gs)
					tapAllManaSources(gs, seat)
				}
			}
		}

		// Instant-speed spells (instants + flash creatures/permanents).
		if !acted {
			castable := buildInstantCastableList(gs, seatIdx)
			if len(castable) > 0 {
				chosen := seat.Hat.ChooseCastFromHand(gs, seatIdx, castable)
				if chosen != nil {
					before := len(seat.Hand)
					err := gameengine.CastSpell(gs, seatIdx, chosen, nil)
					if err == nil && len(seat.Hand) < before {
						acted = true
						gameengine.StateBasedActions(gs)
						drainStack(gs)
						tapAllManaSources(gs, seat)
					}
				}
			}
		}

		if !acted {
			break
		}
		actedAny = true
	}
	return actedAny
}

// hasAffordableInstantPlay reports whether the seat plausibly has an
// instant-speed play available right now, computed from POTENTIAL (untapped)
// mana via AvailableManaEstimate — which counts untapped lands + mana rocks
// WITHOUT tapping anything. It returns true if the seat could afford at least
// one instant-speed spell in hand from that potential, OR has at least one
// legal instant-speed activated ability.
//
// This is the gate that keeps runInstantPriority from eagerly tapping out the
// whole mana base when the hat has nothing to do. It is intentionally
// optimistic: a false positive just taps as before (status quo, harmless),
// while a false negative would skip a window the hat wanted — so when uncertain
// we lean toward returning true.
func hasAffordableInstantPlay(gs *gameengine.GameState, seatIdx int) bool {
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return false
	}
	seat := gs.Seats[seatIdx]
	if seat == nil || seat.Hat == nil {
		return false
	}

	// Potential (untapped) mana, computed WITHOUT tapping anything.
	potential := gameengine.AvailableManaEstimate(gs, seat)

	// 1) Any instant-speed spell in hand affordable from potential mana?
	for _, c := range seat.Hand {
		if c == nil || isLand(c) {
			continue
		}
		if hasNoManaCost(c) {
			continue
		}
		if !isInstantSpeed(c) || (len(gs.Stack) == 0 && gameengine.CardHasCounterSpell(c)) {
			continue
		}
		if gameengine.CalculateTotalCost(gs, c, seatIdx) <= potential {
			return true
		}
	}

	// 2) Any legal instant-speed activated ability? buildActivationOptions
	// already filters by timing legality (sorcery-speed excluded) and by
	// affordability — but it gates affordability off seat.Mana.Total()
	// (already-floated mana), which is empty before the tap. To avoid a
	// false negative for an ability that's only payable once we tap, float
	// the potential mana into a throwaway copy of the seat's pool first,
	// probe, then restore. We never mutate the real battlefield tap state.
	if probeActivationOptionsWithPotential(gs, seat, seatIdx) {
		return true
	}

	return false
}

// probeActivationOptionsWithPotential reports whether the seat has at least
// one legal instant-speed activated ability once its POTENTIAL mana is taken
// into account. It temporarily inflates the seat's typed mana pool by the
// untapped-source potential, runs buildActivationOptions, then restores the
// pool exactly. No battlefield permanent is tapped and no real mana is spent.
func probeActivationOptionsWithPotential(gs *gameengine.GameState, seat *gameengine.Seat, seatIdx int) bool {
	gameengine.EnsureTypedPool(seat)
	floated := seat.Mana.Total()
	potential := gameengine.AvailableManaEstimate(gs, seat)
	// AvailableManaEstimate already includes the floated pool; the extra
	// untapped-source mana is the difference.
	extra := potential - floated
	if seat.Mana == nil {
		return len(buildActivationOptions(gs, seatIdx, gs.Phase)) > 0
	}
	saved := seat.Mana.Any
	if extra > 0 {
		seat.Mana.Any += extra
	}
	has := len(buildActivationOptions(gs, seatIdx, gs.Phase)) > 0
	seat.Mana.Any = saved
	return has
}

// buildInstantCastableList returns cards from hand that can be cast at
// instant speed: actual instants and permanents with flash.
func buildInstantCastableList(gs *gameengine.GameState, seatIdx int) []*gameengine.Card {
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return nil
	}
	seat := gs.Seats[seatIdx]
	if seat == nil || len(seat.Hand) == 0 {
		return nil
	}
	gameengine.EnsureTypedPool(seat)
	availableMana := seat.Mana.Total()

	var out []*gameengine.Card
	for _, c := range seat.Hand {
		if c == nil || isLand(c) {
			continue
		}
		if hasNoManaCost(c) {
			continue
		}
		if !isInstantSpeed(c) {
			continue
		}
		cost := gameengine.CalculateTotalCost(gs, c, seatIdx)
		if cost > availableMana {
			continue
		}
		if !gameengine.CanPayMandatoryAdditionalCosts(gs, seatIdx, c) {
			continue
		}
		// The same target gates as the main-phase list: a counterspell
		// needs a spell, a spell that targets a spell or ability needs
		// something on the stack (#1465 r5: Deflecting Swat cast in an end
		// step with an empty stack), removal needs a creature.
		if gameengine.CardHasCounterSpell(c) && !hasCounterableTarget(gs, seatIdx) {
			continue
		}
		if spellNeedsStackTarget(c) && len(gs.Stack) == 0 {
			continue
		}
		if needsTargetCreature(c) && !hasTargetCreature(gs, seatIdx) {
			continue
		}
		out = append(out, c)
	}
	return out
}

// isInstantSpeed returns true if the card can be cast at instant speed.
func isInstantSpeed(c *gameengine.Card) bool {
	if c == nil {
		return false
	}
	if containsType(c.Types, "instant") {
		return true
	}
	// Check Types for "flash" (some tokens/copies mark it there).
	for _, t := range c.Types {
		if strings.EqualFold(t, "flash") {
			return true
		}
	}
	// Check AST abilities for the Flash keyword.
	if c.AST != nil {
		for _, ab := range c.AST.Abilities {
			if kw, ok := ab.(*gameast.Keyword); ok {
				if strings.EqualFold(kw.Name, "flash") {
					return true
				}
			}
		}
	}
	return false
}

// drainStack resolves all items on the stack (triggered abilities and
// spells) until the stack is empty. This is called at phase/step
// boundaries where the rules require the stack to be empty before moving
// to the next phase. The loop alternates ResolveStackTop with SBA checks
// and priority rounds, mirroring the comp rules priority loop (CR §117).
//
// Safety cap prevents infinite loops from malformed triggered abilities.
func drainStack(gs *gameengine.GameState) {
	const maxIterations = 64
	for i := 0; i < maxIterations; i++ {
		if len(gs.Stack) == 0 {
			return
		}
		if gs.CheckEnd() {
			return
		}
		// Give players priority to respond before resolving.
		gameengine.PriorityRound(gs)
		if len(gs.Stack) == 0 {
			return
		}
		// Resolve the top item.
		gameengine.ResolveStackTop(gs)
		// Check SBAs after resolution — may push more triggers.
		gameengine.StateBasedActions(gs)
	}
}

// landSubtypeColor returns the mana color for a land's basic land
// subtype, or "" if no recognized subtype is present. When a land has
// MULTIPLE basic land subtypes (original duals, shocklands, triomes),
// we return "any" — the engine's AddMana "any" bucket lets the cost
// checker spend it on any color, which is the correct MVP behavior
// (a Watery Grave can tap for U or B; "any" is a safe superset).
//
// CR SS305.6: Plains={W}, Island={U}, Swamp={B}, Mountain={R}, Forest={G}.
func landSubtypeColor(c *gameengine.Card) string {
	if c == nil {
		return ""
	}
	found := 0
	var color string
	for _, t := range c.Types {
		switch t {
		case "plains":
			found++
			color = "W"
		case "island":
			found++
			color = "U"
		case "swamp":
			found++
			color = "B"
		case "mountain":
			found++
			color = "R"
		case "forest":
			found++
			color = "G"
		}
	}
	if found == 0 {
		return ""
	}
	if found == 1 {
		return color
	}
	// Multi-subtype land (dual, triome) — use "any" as a safe superset.
	return "any"
}

// oracleIndicatesETBTapped detects "enters tapped" or "enters the
// battlefield tapped" from the card's oracle text (stored in AST).
// This covers the ~584 lands with unconditional ETB-tapped oracle text
// that lack per-card handlers.
//
// IMPORTANT: we skip cards whose oracle text also contains "unless" or
// "pay" near the "enters tapped" clause, because those are CONDITIONAL
// enters-tapped (check lands, fast lands, shock lands) that need per-card
// handlers to evaluate the condition. Those per-card ETB handlers fire
// separately after this function is called.
func oracleIndicatesETBTapped(c *gameengine.Card) bool {
	if c == nil {
		return false
	}
	// OracleTextLower reconstructs the oracle text from AST ability raws.
	// For lands with "this land enters tapped" as a Static ability, the
	// raw text is included in the reconstruction.
	oracle := gameengine.OracleTextLower(c)
	if oracle == "" {
		return false
	}
	// Look for unconditional "enters tapped" / "enters the battlefield tapped".
	idx := strings.Index(oracle, "enters tapped")
	if idx < 0 {
		idx = strings.Index(oracle, "enters the battlefield tapped")
	}
	if idx < 0 {
		return false
	}
	// Extract the sentence containing the ETB clause. We look at the text
	// from the start of the current sentence (last period or start of text)
	// to the next period or end of text.
	sentStart := strings.LastIndex(oracle[:idx], ".") + 1
	sentEnd := strings.Index(oracle[idx:], ".")
	if sentEnd < 0 {
		sentEnd = len(oracle) - idx
	}
	sentence := oracle[sentStart : idx+sentEnd]
	// If the sentence contains "unless" or "pay", it's conditional — skip.
	// Per-card ETB handlers (shocklands, check lands, fast lands) handle
	// these cards with proper battlefield inspection.
	if strings.Contains(sentence, "unless") || strings.Contains(sentence, "pay") {
		return false
	}
	// "If you don't, this land enters tapped" after a reveal is decided as
	// the land enters (gameengine.ApplyRevealOrEntersTapped).
	if strings.Contains(sentence, "if you don't") || gameengine.HasRevealOrEntersTapped(c) {
		return false
	}
	return true
}

// ---------------------------------------------------------------------------
// Activated-ability option builder (FIX 1)
// ---------------------------------------------------------------------------

// buildActivationOptions walks all permanents controlled by seatIdx and
// returns legal, non-mana activated ability options. Each option has passed
// stax checks, timing restrictions, tap/mana cost gating, and summoning
// sickness validation.
//
// `phase` is "main" or "combat" — used for sorcery-speed timing restrictions.
//
// Mana abilities are excluded (they resolve inline via tapAllManaSources).
// Exhaust abilities that have already been used are excluded.
// Summoning-sick creatures with tap-cost abilities are excluded.
func buildActivationOptions(gs *gameengine.GameState, seatIdx int, phase string) []gameengine.Activation {
	return buildActivationOptionsWithMana(gs, seatIdx, phase, -1)
}

// buildActivationOptionsWithMana is buildActivationOptions gated on
// availableMana instead of the floating pool (a negative value means
// the pool). Callers pass the seat's untapped potential to ask whether
// tapping mana would open up an activation.
func buildActivationOptionsWithMana(gs *gameengine.GameState, seatIdx int, phase string, availableMana int) []gameengine.Activation {
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return nil
	}
	seat := gs.Seats[seatIdx]
	if seat == nil || seat.Hat == nil {
		return nil
	}

	gameengine.EnsureTypedPool(seat)
	// Evaluated only when a sacrifice-for-mana ability is found (rare).
	payoffKnown, payoffOut := false, false
	outletUseful := func() bool {
		if !payoffKnown {
			payoffKnown, payoffOut = true, gameengine.SacrificeOutletUseful(gs, seatIdx)
		}
		return payoffOut
	}
	if availableMana < 0 {
		availableMana = seat.Mana.Total()
	}

	// Borrowed activated abilities ("has all activated abilities of")
	// are current before they are offered.
	gameengine.RefreshBorrowedActivated(gs, seatIdx)

	var options []gameengine.Activation

	for _, perm := range seat.Battlefield {
		if perm == nil || perm.Card == nil || perm.Card.AST == nil {
			continue
		}
		if perm.Controller != seatIdx {
			continue
		}
		// A phased-out permanent's abilities can't be activated
		// (gameengine.ActivateAbility refuses them); offering one would
		// end the activation loop on its refusal.
		if perm.PhasedOut {
			continue
		}

		for idx, ab := range perm.Card.AST.Abilities {
			act, ok := ab.(*gameast.Activated)
			if !ok {
				continue
			}

			// Skip mana abilities — they resolve inline, not through Hat —
			// except a sacrifice outlet that makes mana while a payoff for
			// creatures dying is out and a creature can come back or the
			// drain is lethal (Phyrexian Altar with Zulaport Cutthroat and
			// Gravecrawler): the sacrifice is the point (death_payoff.go).
			if gameengine.IsManaAbility(perm, idx) &&
				!(gameengine.SacrificeCreatureManaAbility(perm, idx) && outletUseful()) {
				continue
			}

			// Stax check (Null Rod, Cursed Totem, Grand Abolisher, split second).
			supp := gameengine.StaxCheck(gs, seatIdx, perm, idx)
			if supp.Suppressed {
				continue
			}

			// Exhaust check — already used this game.
			if gameengine.IsExhaustAbility(perm, idx) && gameengine.IsExhausted(perm, idx) {
				continue
			}

			// A hideaway "play the exiled card" ability that would do
			// nothing now: no hidden card left, or its condition fails.
			if !gameengine.HideawayPlayUseful(gs, perm, idx) {
				continue
			}

			// Tap-cost check: can't tap an already-tapped permanent.
			if act.Cost.Tap && perm.Tapped {
				continue
			}

			// Summoning sickness: creatures can't use tap-symbol abilities
			// on the turn they entered (CR §302.6) — unless they have
			// haste (CR §702.10c). r102: this enumerator mirrored the
			// engine gate in activation.go, including its missing haste
			// arm, so the AI never even considered a {T} ability on a
			// hasty creature.
			if act.Cost.Tap && perm.SummoningSick && perm.IsCreature() &&
				!gs.HasKeywordOf(perm, "haste") {
				continue
			}

			// Mana cost check. An {X} ability needs X >= 1 to do anything
			// (#1291: X was free, so Soothsaying's {X} ran ~220 times a game).
			if act.Cost.Mana != nil {
				need := act.Cost.Mana.CMC() + gameengine.ActivationXCount(act)
				if need > availableMana {
					continue
				}
			}

			// Life cost check. Not applied to planeswalkers: a PayLife
			// there is a legacy encoding of the loyalty adjustment (the
			// planeswalker block below gates it against loyalty counters,
			// not the player's life).
			if act.Cost.PayLife != nil && *act.Cost.PayLife > 0 && !perm.IsPlaneswalker() {
				if seat.Life <= *act.Cost.PayLife {
					continue
				}
			}

			// Sacrifice cost check: must have a valid target to sacrifice.
			if act.Cost.Sacrifice != nil {
				if len(gameengine.FindSacrificeVictims(gs, seatIdx, perm, act)) == 0 {
					continue
				}
			}

			// Discard cost check: must have enough cards in hand.
			if act.Cost.Discard != nil && *act.Cost.Discard > 0 {
				if len(seat.Hand) < *act.Cost.Discard {
					continue
				}
			}

			// "Exile N cards from your graveyard" cost (#1291).
			if !gameengine.PerCardOwnsActivated(perm.Card.DisplayName()) &&
				!gameengine.GraveyardExileCostsPayable(gs, seatIdx, act) {
				continue
			}

			// "Tap N untapped <permanents> you control" cost.
			if !gameengine.PerCardOwnsActivated(perm.Card.DisplayName()) &&
				!gameengine.TapUntappedCostsPayable(gs, seatIdx, perm, act) {
				continue
			}

			// Remove-counter cost check (CR §602.1b) — only OFFER a "remove N
			// <kind> counters from this: …" ability when the permanent has at
			// least N of that counter. Mirrors the payment-side enforcement in
			// ActivateAbility (and its per_card-owner skip) so the Hat never
			// picks an ability that would reject for insufficient counters and
			// prematurely break the activation loop.
			if n, kind, ok := gameengine.RemoveCounterCostSpec(act.Cost); ok &&
				!gameengine.PerCardOwnsActivated(perm.Card.DisplayName()) {
				if perm.Counters == nil || perm.Counters[kind] < n {
					continue
				}
			}

			// Channel-style abilities have costs in Extra that include
			// "discard this card" — these are hand-activated, not battlefield.
			// Skip them since the engine doesn't model hand activations.
			if hasChannelCost(act) {
				continue
			}

			// "Activate only once each turn" (CR 602.5b): already used.
			if !gameengine.ActivationLimitAllows(gs, perm, idx) {
				continue
			}

			// A required target with no legal choice (CR 602.2b): the
			// engine rejects the activation, so don't offer it (#1465 r5:
			// The Black Gate / Minas Morgul with no creature anywhere).
			if !gameengine.ActivationTargetsAvailable(gs, seatIdx, perm, idx) {
				continue
			}

			// Sorcery-speed timing restriction: only allowed during main
			// phases when the stack is empty.
			if act.TimingRestriction == "sorcery" {
				if phase != "main" || len(gs.Stack) > 0 {
					continue
				}
			}

			// Planeswalker loyalty abilities (CR §606): only one per turn
			// (§606.3), sorcery speed, and a minus ability needs at least
			// that many loyalty counters (§606.5). Thor encodes the
			// loyalty cost as a Cost.Extra string ("+1" / "−3" / "0" —
			// gameengine.LoyaltyCost); legacy datasets parsed minus costs
			// into PayLife, kept as a fallback.
			if perm.IsPlaneswalker() {
				if perm.Flags != nil && perm.Flags["loyalty_used_this_turn"] > 0 {
					continue
				}
				// Loyalty abilities are main-phase, empty-stack only —
				// same gate as TimingRestriction == "sorcery" above.
				if phase != "main" || len(gs.Stack) > 0 {
					continue
				}
				need := 0
				if d, ok := gameengine.LoyaltyCost(act); ok {
					if d < 0 {
						need = -d
					}
				} else if act.Cost.PayLife != nil && *act.Cost.PayLife > 0 {
					need = *act.Cost.PayLife
				}
				if need > 0 {
					loyalty := 0
					if perm.Counters != nil {
						loyalty = perm.Counters["loyalty"]
					}
					if loyalty < need {
						continue
					}
				}
			}

			options = append(options, gameengine.Activation{
				Permanent: perm,
				Ability:   idx,
			})
		}
	}

	return options
}

// runCombatActivations offers activated ability activations to the attacking
// player after blockers are declared but before damage. This is the window
// for ninjutsu-like abilities, pump effects, sacrifice outlets, etc.
// Capped at maxCombatActivations per player.
//
// Note: Ninjutsu itself is handled by CheckNinjutsuRefactored in combat.go;
// this function covers OTHER activated abilities during combat (equip won't
// fire here since it's sorcery-speed, but sacrifice outlets and pump will).
func runCombatActivations(gs *gameengine.GameState, seatIdx int) {
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return
	}
	seat := gs.Seats[seatIdx]
	if seat == nil || seat.Hat == nil {
		return
	}
	maxCombatActivations := 2
	for _, p := range seat.Battlefield {
		if p != nil && p.IsCreature() {
			maxCombatActivations++
		}
	}
	if maxCombatActivations > 8 {
		maxCombatActivations = 8
	}
	for actCount := 0; actCount < maxCombatActivations; actCount++ {
		options := buildActivationOptions(gs, seatIdx, "combat")
		if len(options) == 0 {
			// The pool empties between steps (CR 106.4), so the float
			// from the main phase is gone. Tap up only when the untapped
			// potential would open an activation; whatever goes unspent
			// is released back to its source as the step ends.
			potential := gameengine.AvailableManaEstimate(gs, seat)
			if len(buildActivationOptionsWithMana(gs, seatIdx, "combat", potential)) == 0 {
				break
			}
			tapAllManaSources(gs, seat)
			options = buildActivationOptions(gs, seatIdx, "combat")
		}
		if len(options) == 0 {
			break
		}
		chosen := seat.Hat.ChooseActivation(gs, seatIdx, options)
		if chosen == nil {
			break
		}
		err := gameengine.ActivateAbility(gs, seatIdx, chosen.Permanent, chosen.Ability, nil)
		if err != nil {
			break
		}
		gameengine.StateBasedActions(gs)
		if gs.CheckEnd() {
			return
		}
	}
}

// hasChannelCost returns true if an activated ability has Channel-style
// costs in its Extra field (e.g. "discard this card", "channel - {3}{R}").
// These abilities are designed to be activated from hand, not battlefield.
func hasChannelCost(act *gameast.Activated) bool {
	for _, extra := range act.Cost.Extra {
		lower := strings.ToLower(extra)
		if strings.Contains(lower, "discard this card") || strings.Contains(lower, "channel") {
			return true
		}
	}
	return false
}
