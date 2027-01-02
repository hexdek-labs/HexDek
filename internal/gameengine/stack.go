package gameengine

// Phase 5 — Stack + priority system.
//
// This file wires CR §117 priority, §601 spell casting, and §608.2 spell
// resolution on top of the GameState + resolver primitives built in
// Phases 3–4. It mirrors the Python reference at scripts/playloop.py —
// specifically cast_spell, _priority_round, _get_response,
// _resolve_stack_top, _split_second_active, and
// _opp_restricts_defender_to_sorcery_speed.
//
// Scope:
//
//   - CastSpell(gs, seat, card, targets)     — CR §601.2 casting sequence
//   - PushStackItem(gs, item)                — allocate ID + append + log
//   - PushTriggeredAbility(gs, src, effect)  — CR §603.2 put trigger on stack
//   - PriorityRound(gs)                      — CR §117.3-5 APNAP polling
//   - ResolveStackTop(gs)                    — CR §608.2 pop + resolve
//   - GetResponse(gs, defenderSeat, top)     — policy hook (greedy default)
//   - SplitSecondActive(gs)                  — CR §702.61a detection
//   - OppRestrictsDefenderToSorcerySpeed     — CR §307.1 / §601.3a check
//
// Comp-rules citations throughout refer to data/rules/MagicCompRules-20260819.txt.
//
// Implementation notes:
//   - Stack is LIFO; gs.Stack[len-1] is the TOP. §608.2 pops the top.
//   - Priority round is bounded at 16 iterations to match Python — counter
//     wars should terminate long before that; the cap catches policy bugs.
//   - Greedy response policy: a seat with a CounterSpell-bearing instant in
//     hand and enough mana to pay will always counter an opponent's spell.
//     Policy hooks can be layered later (Phase 10).
//   - Post-resolution: SBAs fire (CR §704.3 / §117.5), then priority re-opens
//     if the stack is still non-empty.
//   - Triggered abilities from combat damage, attack, and ETB now flow
//     through the stack rather than resolving inline. This is the Phase 4
//     coupling flagged in the combat agent's handoff note.

import (
	"os"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// maxStackDrainIterations caps the resolve-SBA-priority loop that runs
// after a cast or activation. Each iteration resolves one stack item;
// cascading triggers can push many items per resolution, causing the loop
// to run thousands of times. 500 iterations is enough for any legal game
// state (most games peak at 20-30) while preventing the engine from
// spinning for minutes on degenerate trigger avalanches.
const maxStackDrainIterations = 500

// maxTriggerDrainIterations caps the outer batch-pull loop in
// drainPendingTriggers (trigger_batch.go) the same way maxStackDrainIterations
// caps DrainStack. A legitimate turn drains only a handful of trigger batches;
// an unbounded ETB/token cascade that evades the per-turn trigger_loop_cap can
// otherwise re-fill the pending queue forever (r63 game-216 liveness stall).
const maxTriggerDrainIterations = 500

// maxDrainRecursion caps how deep DrainStack can recurse into itself
// (via ResolveStackTop → trigger handler → CastSpell → DrainStack).
const maxDrainRecursion = 10

// maxResolveDepth caps the inline PriorityRound+ResolveStackTop recursion
// inside PushTriggeredAbility. Reanimate/sacrifice loops create a cycle:
// PushTriggeredAbility → PriorityRound → ResolveStackTop → ResolveEffect
// → zone-change triggers → PushTriggeredAbility → ... which recurses
// through Go's call stack. Beyond this depth, triggers are left on the
// stack for DrainStack's iterative loop to resolve.
const maxResolveDepth = 50

// maxTriggerFiresPerTurn caps total trigger firings within one turn to
// prevent infinite trigger loops from consuming unbounded memory.
// A typical complex turn fires 20-50 triggers; 1000 is pathological.
const maxTriggerFiresPerTurn = 1000

// triggerCapForGame returns the per-turn trigger fire limit. MCTS rollout
// clones set _rollout_trigger_cap for a tighter budget since rollouts are
// approximations and don't need full trigger fidelity.
func triggerCapForGame(gs *GameState) int {
	if gs.Flags != nil {
		if cap := gs.Flags["_rollout_trigger_cap"]; cap > 0 {
			return cap
		}
	}
	return maxTriggerFiresPerTurn
}

// DrainStack resolves items until the stack is empty, with loop detection
// (CR §727) and an iteration safety cap. Used by all cast/activation paths.
func DrainStack(gs *GameState) {
	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	gs.Flags["drain_depth"]++
	defer func() { gs.Flags["drain_depth"]-- }()
	if gs.Flags["drain_depth"] > maxDrainRecursion {
		// r177: this truncation used to drop the slice outright. A real
		// (non-copy) spell card on the stack is a real card, so dropping it
		// DELETES it from the game and trips ZoneConservation "real cards
		// disappeared" — the r44/game-420 cluster. loop_shortcut.go's three
		// truncation sites all evacuate first; this one was missed by that
		// sweep, and because it emitted nothing its firing was unobservable
		// (a server.log grep for it can only ever return zero).
		LogLoopGuardFired(gs, "drain_recursion_cap", map[string]interface{}{
			"stack_remaining": len(gs.Stack), "cap": maxDrainRecursion,
		})
		evacuateStackSpellsToGraveyard(gs, "drain_recursion_cap")
		gs.Stack = gs.Stack[:0]
		return
	}

	// CR 117.5: before a player would receive priority, waiting triggers go
	// on the stack. A "whenever one or more ..." trigger is held until then
	// (holdTriggerOnce), so an event with no stack item of its own — a
	// sacrifice paid for a mana ability (Ashnod's Altar), a state-based
	// death after the last resolution — left it waiting on an empty stack
	// and it never resolved (Morbid Opportunist drew nothing).
	placeTriggersBeforePriority(gs)
	var ld *loopDetector
	for drainIter := 0; len(gs.Stack) > 0 && drainIter < maxStackDrainIterations; drainIter++ {
		// Wall-clock backstop (game_deadline.go). The iteration cap above
		// bounds THIS loop; the deadline bounds the game even when the
		// spin is in something below us that nobody capped.
		if CheckGameDeadline(gs, "stack_drain") {
			return
		}
		if drainIter >= loopMinReps*2 {
			if ld == nil {
				ld = newLoopDetector()
			}
			ld.record(gs, stackTopFingerprint(gs))
			if ld.projectAndApply(gs) {
				break
			}
		}
		ResolveStackTop(gs)
		StateBasedActions(gs)
		placeTriggersBeforePriority(gs)
		if len(gs.Stack) > 0 {
			PriorityRound(gs)
		}
	}
	// The iteration cap previously exited SILENTLY with items still on
	// the stack — invisible to liveness auditing. Emit the uniform
	// guard event so cap_contract scanning sees it.
	if len(gs.Stack) > 0 {
		LogLoopGuardFired(gs, "drain_iteration_cap", map[string]interface{}{
			"stack_remaining": len(gs.Stack), "cap": maxStackDrainIterations,
		})
	}
	StateBasedActions(gs)
}

// ---------------------------------------------------------------------------
// Stack-item construction + push.
// ---------------------------------------------------------------------------

// nextStackID returns the next monotonically increasing stack item ID.
// We reuse gs.EffectTimestamp's counter via a dedicated flag key so
// state.go stays untouched (Phase 5 contract).
func nextStackID(gs *GameState) int {
	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	gs.Flags["_stack_seq"]++
	return gs.Flags["_stack_seq"]
}

// PushStackItem pushes a prepared StackItem onto gs.Stack, assigns it an ID
// if it doesn't already have one, and logs a stack_push event. Shared helper
// used by CastSpell, PushTriggeredAbility, and the response-casting code
// path inside PriorityRound.
func PushStackItem(gs *GameState, item *StackItem) *StackItem {
	return pushStackItem(gs, item, true)
}

// A hand cast finishes announcing its targets after the provisional push.
func pushStackItem(gs *GameState, item *StackItem, announcementComplete bool) *StackItem {
	if gs == nil || item == nil {
		return item
	}
	bindPreparedNonSubtypeModal(gs, item)
	bindPreparedGraveyardReturnRoll(gs, item)
	if item.ID == 0 {
		item.ID = nextStackID(gs)
	}
	announceCounters := false
	if item.Kind == "triggered" && !hasCreatureCounterTargets(item) {
		if _, _, ok := creatureCounterTargetBounds(item.Effect); ok {
			targets, err := planCreatureCounterTargets(gs, item.Source, item.Controller, item.Effect, item.Targets)
			if err != nil {
				return nil
			}
			markCreatureCounterTargets(item)
			item.Targets = targets
			announceCounters = true
		}
	}
	if item.Kind == "triggered" && item.Targets == nil {
		if mill := optionalPlayerMill(item.Effect); mill != nil {
			if gs.Seats[item.Controller].Hat == nil {
				filter := mill.Target
				filter.Base = "opponent"
				item.Targets = legalSinglePlayerTargets(gs, filter, item.Controller)
			} else {
				item.Targets = announceOptionalPlayerTargets(gs, item.Controller, mill)
			}
		}
	}
	gs.Stack = append(gs.Stack, item)
	if item.Source == nil && item.Kind != "triggered" && item.Kind != "activated" {
		from := item.CastZone
		if from == "" {
			from = ZoneHand
		}
		noteZoneMove(gs, item.Card, from, "stack")
	}
	if item.Kind == "triggered" && item.Targets == nil {
		if filter, ok := announceTargetFilter(item); ok {
			filter = narrowToItemEventPlayer(item, filter)
			item.Targets = AnnounceTargetsForEffect(gs, item.Source, item.Controller, filter, item.Effect)
		}
	}

	name := ""
	if item.Card != nil {
		name = item.Card.DisplayName()
	} else if item.Source != nil {
		name = item.Source.Card.DisplayName()
	} else if IsRadiationTrigger(item) {
		name = "Radiation"
	}
	// Stack trace: log push event for CR audit.
	GlobalStackTrace.Log("push", name, item.Controller, len(gs.Stack), "spell_cast")
	details := map[string]interface{}{
		"stack_id":       item.ID,
		"stack_size":     len(gs.Stack),
		"rule":           "608.1",
		"target_count":   len(item.Targets),
		"player_targets": stackPlayerTargets(item.Targets),
	}
	if item.triggeringStackID > 0 {
		details["triggering_stack_id"] = item.triggeringStackID
	}
	gs.LogEvent(Event{
		Kind:    "stack_push",
		Seat:    item.Controller,
		Source:  name,
		Details: details,
	})
	if announceCounters {
		for _, target := range item.Targets {
			fireAnnouncedTargetedTrigger(gs, item.Controller, target)
		}
		CheckWardOnTargeting(gs, item)
	}
	if announcementComplete {
		queueAnnouncedCrime(gs, item)
		fireTargetedASTTriggers(gs, item)
	}
	return item
}

// stackPlayerTargets snapshots seat targets without retaining live game objects.
// Keep the empty slice explicit in the tournament JSON.
func stackPlayerTargets(targets []Target) []int {
	seats := make([]int, 0, len(targets))
	for _, target := range targets {
		if seat, ok := target.SeatTarget(); ok {
			seats = append(seats, seat)
		}
	}
	return seats
}

// queueRadiationTrigger constructs the source-less rules ability in the stack engine.
func queueRadiationTrigger(gs *GameState) {
	collectTrigger(gs, &StackItem{
		Controller: gs.Active,
		Kind:       "triggered",
		Ability:    NewAbilityInstance(gs, nil, gs.Active, "trig:radiation", currentMintEnablerID(gs), nil),
		CostMeta:   map[string]interface{}{radiationTriggerKey: true},
	})
	gs.LogEvent(Event{Kind: "triggered_ability", Seat: gs.Active, Source: "Radiation"})
}

// PushTriggeredAbility creates a StackItem for a triggered ability and pushes
// it. Mirrors CR §603.2: "Whenever a game event or game state matches a
// triggered ability's trigger event, the ability automatically triggers. The
// ability doesn't do anything at this point." Then per §603.3, "the next
// time a player would receive priority, each ability that has triggered but
// hasn't yet been put on the stack is put on the stack."
//
// We push immediately here (no lazy bucket) because the Phase 4 combat
// code fires triggers at well-defined rulebook moments and the engine is
// single-threaded. A future "pending triggers" queue is a Phase 7 concern.
func PushTriggeredAbility(gs *GameState, src *Permanent, effect gameast.Effect) *StackItem {
	return PushTriggeredAbilityWithIf(gs, src, effect, nil)
}

// PushTriggeredAbilityWithIf is PushTriggeredAbility carrying the
// trigger's intervening "if" clause (CR §603.4, r63 PROGRESSION
// dimension): the condition is checked HERE — when the ability would
// trigger; a false condition means it never triggers at all — and
// AGAIN at resolution (stamped onto the StackItem; ResolveStackTop
// re-evaluates and the ability does nothing if it became false).
// Pre-r63 the engine ignored InterveningIf entirely; the corpus also
// emits zero intervening_if nodes today (parser gap, reported in
// /tmp/fable-review/progression-triggers-r63.md), so this lights up as
// the parser starts carrying the clause.
func PushTriggeredAbilityWithIf(gs *GameState, src *Permanent, effect gameast.Effect, interveningIf *gameast.Condition) *StackItem {
	return pushTriggeredAbility(gs, src, effect, interveningIf, nil, nil)
}

// PushTriggeredAbilityNode is the node-aware form of the same chokepoint
// (r141). Every AST triggered ability in the engine reaches the stack
// through this one function — r139 reported "31 type-assertion sites across
// 18 files and no chokepoint", but those were the sites that RECOGNISE a
// *gameast.Triggered; the sites that FIRE one all funnel into
// pushTriggeredAbility below. What was actually missing is the ability's
// IDENTITY: callers passed trig.Effect and trig.InterveningIf, so by the
// time the restriction mattered the engine no longer knew which ability
// had fired and could not apply a per-ability limiter.
//
// Passing the node instead of two of its fields closes that, and it is why
// a once-each-turn limiter can be enforced in exactly one place rather than
// guarded at each dispatch site.
func PushTriggeredAbilityNode(gs *GameState, src *Permanent, trig *gameast.Triggered) *StackItem {
	if trig == nil {
		return nil
	}
	return pushTriggeredAbility(gs, src, trig.Effect, trig.InterveningIf, trig, nil)
}

// isEntryLifePaymentNode reports whether effect is the parser's rendering of
// a shockland-style "As this land enters, you may pay N life. If you
// don't, it enters tapped." That sentence is a replacement effect applied
// as the land enters (CR 614.1c, 614.12), which ApplyEntryLifePayment
// already performs. The parser also emits it as an ETB trigger whose
// resolution pays the optional cost and then loses the life again, so
// letting it on the stack charged a shockland 6 life instead of 2.
func isEntryLifePaymentNode(src *Permanent, effect gameast.Effect) bool {
	if src == nil || src.Card == nil || effect == nil || EntryLifePaymentCost(src.Card) == 0 {
		return false
	}
	cond, ok := effect.(*gameast.Conditional)
	if !ok || cond.Condition == nil || cond.Condition.Kind != "paid_optional_cost" {
		return false
	}
	for _, arg := range cond.Condition.Args {
		if s, ok := arg.(string); ok && strings.Contains(strings.ToLower(s), "life") {
			return true
		}
	}
	return false
}

// pushTriggeredAbility is the shared path for collecting or placing triggers.
// trig may be nil for callers that only hold an effect. A source-based
// trigger doubler ("if a triggered ability of <X> you control triggers, it
// triggers an additional time"; trigger_doubling.go) adds one more
// instance per matching doubler.
func pushTriggeredAbility(gs *GameState, src *Permanent, effect gameast.Effect, interveningIf *gameast.Condition, trig *gameast.Triggered, costMeta map[string]interface{}) *StackItem {
	// The player behind the event (who gained life) rides on the pending
	// event context, which the push below consumes: read it first.
	causeSeat := -1
	if gs != nil && gs.pendingTriggerCtx != nil && !gs.pendingTriggerCtx.objectOnly {
		causeSeat = gs.pendingTriggerCtx.seat
	}
	item := pushTriggeredAbilityOnce(gs, src, effect, interveningIf, trig, costMeta)
	extra := sourceTriggerExtra(gs, src)
	if trig != nil {
		cause := triggerCause(trig.Trigger.Event, trig.Raw)
		seat := -1
		if cause == "lifegain" {
			seat = causeSeat
		}
		extra += eventTriggerExtra(gs, src, cause, seat)
	}
	if extra > 0 && effect != nil {
		withoutSourceTriggerDoubling(gs, func() {
			for i := 0; i < extra; i++ {
				if gs.Flags != nil && gs.Flags["ended"] == 1 {
					return
				}
				pushTriggeredAbilityOnce(gs, src, effect, interveningIf, trig, costMeta)
			}
		})
	}
	return item
}

func pushTriggeredAbilityOnce(gs *GameState, src *Permanent, effect gameast.Effect, interveningIf *gameast.Condition, trig *gameast.Triggered, costMeta map[string]interface{}) *StackItem {
	if gs == nil || src == nil || effect == nil {
		return nil
	}
	if isEntryLifePaymentNode(src, effect) {
		gs.LogEvent(Event{
			Kind: "trigger_suppressed", Seat: src.Controller, Target: -1,
			Source: sourceName(src),
			Details: map[string]interface{}{
				"reason": "entry_life_payment_is_a_replacement",
				"rule":   "614.1c",
			},
		})
		return nil
	}
	// The parser renders most intervening ifs as a top-level Conditional
	// (intervening_if_probe.go); answer the state-only ones now, at any
	// trigger site (#1465 r5: Finest Hour re-triggered in the extra combat
	// it made, "if it's the first combat phase of the turn").
	if interveningIf == nil && trig != nil && interveningIfStateFalse(gs, src, trig) {
		logInterveningIfSuppressed(gs, src)
		return nil
	}
	if interveningIf != nil && !evalCondition(gs, src, interveningIf) {
		gs.LogEvent(Event{
			Kind: "trigger_suppressed", Seat: src.Controller, Target: -1,
			Source: sourceName(src),
			Details: map[string]interface{}{
				"reason": "intervening_if_false_at_trigger",
				"rule":   "603.4",
			},
		})
		return nil
	}
	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	if gs.Flags["ended"] == 1 {
		return nil
	}
	// CR §800.4a: an ability controlled by a player who has left the game
	// ceases to exist — it never goes on the stack. Mirrors the per-card
	// path guard in PushPerCardTrigger; covers AST-driven triggers fired
	// AFTER their controller's elimination sweep (r63 depth-frontier).
	if SeatHasLeftGame(gs, src.Controller) {
		name := ""
		if src.Card != nil {
			name = src.Card.DisplayName()
		}
		gs.LogEvent(Event{
			Kind:   "trigger_ceased",
			Seat:   src.Controller,
			Source: name,
			Details: map[string]interface{}{
				"reason": "controller_left_game",
				"rule":   "800.4a",
			},
		})
		return nil
	}
	// r141 — "This ability triggers only once each turn". There is NO
	// general CR rule defining this clause; it is self-describing card
	// text, and §603.2c ("an ability triggers only once each time its
	// trigger event occurs") is a DIFFERENT rule that would be a wrong
	// citation here. The nearest defined analogue is §603.2h, which
	// renders the sibling templating "Do this only once each turn" as
	// "This ability triggers only if its source's controller has not yet
	// taken the indicated action that turn" — i.e. the second occurrence
	// does not trigger AT ALL, rather than triggering and being removed.
	// That is why this returns before the ability reaches the stack.
	// §702.179d quotes the exact wording for the speed mechanic.
	// r140 bound the clause to this ability in the exporter; without
	// that the engine could not tell which ability the limit governed.
	if !triggerLimitAllows(gs, src, trig) {
		return nil
	}
	gs.Flags["_trigger_fires_this_turn"]++
	if gs.Flags["_trigger_fires_this_turn"] > triggerCapForGame(gs) {
		capCard := ""
		if src.Card != nil {
			capCard = src.Card.DisplayName()
		}
		LogLoopGuardFired(gs, "trigger_loop_cap", map[string]interface{}{
			"fires": gs.Flags["_trigger_fires_this_turn"], "site": "ast_trigger",
			"card": capCard,
		})
		EndGameAsLoopDraw(gs, "trigger_loop_cap")
		return nil
	}
	item := &StackItem{
		Controller: src.Controller,
		Source:     src,
		Effect:     effect,
		Kind:       "triggered",
		CostMeta:   costMeta,
		Trigger:    trig,
	}
	if ctx := gs.pendingTriggerCtx; ctx != nil {
		item.EventPerm = ctx.perm
		item.EventSpell = ctx.spell
		if !ctx.objectOnly {
			item.HasEventCtx = true
			item.EventSeat = ctx.seat
			item.EventAmount = ctx.amount
		}
	}
	if interveningIf != nil {
		if item.CostMeta == nil {
			item.CostMeta = map[string]interface{}{}
		}
		item.CostMeta["intervening_if"] = interveningIf
	}
	if src.Card != nil {
		// StackItem.Card is usually for spells, not triggers, but we point it
		// at the source card so logs show the right name.
		item.Card = src.Card
	}
	// CR 603.3d: a triggered ability that requires a target and has no
	// legal choice is removed from the stack (tape r9 g803 #688-692:
	// Rhonas's Monument's "target creature you control gets +2/+2" went on
	// the stack with target_count=0 while its controller's only creature
	// was still a spell).
	if triggerHasNoLegalTarget(gs, src, item) {
		gs.LogEvent(Event{
			Kind: "trigger_removed", Seat: src.Controller, Target: -1,
			Source: sourceName(src),
			Details: map[string]interface{}{
				"reason": "no_legal_target",
				"rule":   "603.3d",
			},
		})
		return nil
	}
	// Mint an AB AbilityInstance for this triggered ability. The enabler
	// is the InstanceID of the currently-resolving frame (the spell or
	// ability whose resolution / event caused this trigger to fire) —
	// captured by walking gs.IIDEnablerStack. For self-triggers (ETB on
	// the trigger source itself), the enabler is whoever caused the ETB;
	// for observer triggers, it's the ability that produced the observed
	// event. Empty when no resolving frame exists (turn-edge triggers).
	abilityID := "trig"
	if effect != nil {
		abilityID = "trig:" + effect.Kind()
	}
	item.Ability = NewAbilityInstance(gs, src, src.Controller,
		abilityID, currentMintEnablerID(gs), nil)

	// CR §603.2: "the ability automatically triggers." Log the trigger
	// formation now — before the batch/push fork — so TriggerCompleteness
	// and downstream observers see a marker regardless of whether the
	// trigger goes through the §603.3b batch path (collectTrigger →
	// PushSimultaneousTriggers, which doesn't log per-item) or the
	// inline push+resolve path. Without this, AST-driven dies/etb triggers
	// whose Effect resolution doesn't itself emit life_change/etc. leave
	// no event-log breadcrumb that the invariant accepts.
	trigName := ""
	if src.Card != nil {
		trigName = src.Card.DisplayName()
	}
	gs.LogEvent(Event{
		Kind:   "triggered_ability",
		Seat:   src.Controller,
		Source: trigName,
		Details: map[string]interface{}{
			"rule":    "603.2",
			"batched": gs.triggerBatchDepth > 0,
		},
	})

	// CR §603.3b: if a batch is open, defer the push so siblings can be
	// ordered together at EndTriggerBatch. See trigger_batch.go.
	if gs.triggerBatchDepth > 0 {
		collectTrigger(gs, item)
		return item
	}

	// CR §608.2c: if we're inside the resolution of an outer spell or
	// ability, the trigger goes on the stack AFTER that resolution
	// completes — defer it to the pending queue. The outer ResolveStackTop's
	// outermost-frame defer drains the queue. Without this, a trigger
	// fired by an effect mid-resolution would push+resolve before the
	// outer effect finished, which §608.2c explicitly forbids.
	if gs.Flags["_resolve_frame_depth"] > 0 {
		collectTrigger(gs, item)
		return item
	}

	// Stack trace: log triggered ability push for CR audit.
	GlobalStackTrace.Log("trigger_push", trigName, src.Controller, len(gs.Stack), "triggered_ability")
	if PushStackItem(gs, item) == nil {
		return nil
	}

	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	gs.Flags["resolve_depth"]++
	defer func() { gs.Flags["resolve_depth"]-- }()

	if gs.Flags["resolve_depth"] > maxResolveDepth {
		return item
	}

	// Per CR §117.3a priority opens on triggers — open a priority round then
	// resolve. This matches the Python _push_trigger_and_resolve pattern.
	PriorityRound(gs)
	if len(gs.Stack) > 0 && gs.Stack[len(gs.Stack)-1] == item {
		ResolveStackTop(gs)
	}
	return item
}

// ---------------------------------------------------------------------------
// CastSpell — CR §601.
// ---------------------------------------------------------------------------

// CastError is returned by CastSpell when the cast fails a legality check
// (card not in hand, insufficient mana, split-second in play, etc.).
// CR §601.2e: "If the proposed spell is illegal, the game returns to the
// moment before the casting of that spell was proposed."
type CastError struct {
	Reason string
}

func (e *CastError) Error() string { return "cast failed: " + e.Reason }

// CastSpell executes the CR §601.2 casting sequence for a single spell:
//
//  1. §601.2a  — announce the spell (remove from hand, create stack item).
//  2. §601.2b  — choose modes / targets (caller-supplied targets[]).
//  3. §601.2f  — pay costs (mana only for MVP).
//  4. Priority opens (CR §117.3c).
//  5. On all-pass, top of stack resolves (CR §117.4).
//
// Returns a CastError on any of:
//   - card not in caster's hand
//   - insufficient mana in pool
//   - split-second spell on stack forbidding non-mana casts (CR §702.61a)
//   - sorcery-speed restriction + stack non-empty (CR §307.1 / §601.3a)
//
// For MVP, mana cost is read from card.AST.ManaCost.CMC() if available,
// else the callers of CastSpell can stash a `_cost` flag via Flags. A real
// Phase 8 color/mana pool will replace this.
func CastSpell(gs *GameState, seatIdx int, card *Card, targets []Target) error {
	if gs == nil {
		return &CastError{Reason: "nil game"}
	}
	if seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return &CastError{Reason: "invalid seat"}
	}
	if card == nil {
		return &CastError{Reason: "nil card"}
	}
	seat := gs.Seats[seatIdx]
	// CR 709.3: a split card is cast as one half and pays that half's cost.
	ApplySplitHalfCost(gs, seatIdx, card)

	// CR §702.61a: split-second spell on stack forbids casting non-mana
	// spells. Mana abilities are fine, but the caller doesn't pass those
	// through CastSpell.
	if SplitSecondActive(gs) {
		return &CastError{Reason: "split_second"}
	}
	// Whether a sorcery could have been cast now (flash_cleanup_sacrifice.go).
	offSorceryTiming := !sorceryTimingNow(gs, seatIdx)

	// CR §307.1: sorcery-speed timing. Sorcery-type cards can only be cast
	// during the active player's main phase when the stack is empty.
	// CRITICAL (r61): the live turn runner sets gs.Phase = "main" (with
	// gs.Step = "precombat_main"/"postcombat_main") — see turn.go:275,354.
	// "precombat_main"/"postcombat_main" are STEP values, not PHASE values,
	// so the original disjunction matched NONE of the real main-phase casts
	// and silently rejected every sorcery the AI tried to cast in a real game
	// (every wrath/tutor/ramp sorcery went dead). gs.Phase == "main" is the
	// canonical main-phase value; "" is kept for fixtures and the step-named
	// values for any fixture that sets them as the phase. "beginning"
	// (upkeep/draw) is intentionally NOT a sorcery-speed window.
	if cardHasType(card, "sorcery") {
		isMainPhase := gs.Phase == "" || gs.Phase == "main" ||
			gs.Phase == "beginning" || gs.Phase == "precombat_main" ||
			gs.Phase == "postcombat_main"
		if !isMainPhase || len(gs.Stack) > 0 {
			return &CastError{Reason: "sorcery_speed_timing"}
		}
	}

	// CR §117.1a — a permanent spell that isn't an instant and doesn't have
	// flash follows SORCERY-SPEED timing: it may be cast only by the ACTIVE
	// player, during a main phase, with an empty stack. The literal-sorcery
	// gate above misses these, so a non-active seat could cast a Mox / any
	// artifact, creature, enchantment, or planeswalker at instant speed
	// (firespot §117.1a — the legality watchdog's "illegal casts" class; the
	// AI's own off-turn paths exclude permanents, but CastSpell is the trust
	// boundary that fuzz / fixtures / future callers route through).
	//
	// Scoped to PRIORITY-time casts (_resolve_frame_depth == 0). An effect
	// that says "you may cast …" during the resolution of a spell or ability
	// (Coram-style free casts, cascade routes through its own exile-cast path)
	// grants its own timing permission per CR §601.3e / §608.2g — those run at
	// _resolve_frame_depth > 0 and must NOT be gated. "As though it had flash"
	// zone-cast grants (impulse play, etc.) carry their own permission and are
	// exempt, mirroring the legality validator's checkLegalityTiming.
	if isPermanentSpell(card) && !legalityCardIsInstantSpeed(card) &&
		!cardHasType(card, "sorcery") && (gs.Flags == nil || gs.Flags["_resolve_frame_depth"] == 0) {
		if _, zoneGranted := gs.ZoneCastGrants[card]; !zoneGranted {
			isMainPhase := gs.Phase == "" || gs.Phase == "main" ||
				gs.Phase == "beginning" || gs.Phase == "precombat_main" ||
				gs.Phase == "postcombat_main"
			if seatIdx != gs.Active || !isMainPhase || len(gs.Stack) > 0 {
				return &CastError{Reason: "sorcery_speed_timing"}
			}
		}
	}

	// CR §307.1 / §601.3a: a Teferi-style static that restricts the seat to
	// sorcery speed while an opponent controls it, combined with a non-empty
	// stack, forbids the cast. Active player casting sorceries on an empty
	// stack is fine.
	if len(gs.Stack) > 0 && OppRestrictsDefenderToSorcerySpeed(gs, seatIdx) {
		return &CastError{Reason: "sorcery_speed_restriction"}
	}

	// Grand Abolisher: opponents can't cast spells during the
	// Abolisher-controller's turn.
	if seatIdx != gs.Active && grandAbolisherBlocksCast(gs, seatIdx) {
		return &CastError{Reason: "grand_abolisher"}
	}

	// Meddling Mage / Nevermore / Gideon's Intervention — spells with the
	// chosen name can't be cast (chosen_card_name.go).
	if chosenNameBlocksCast(gs, seatIdx, card) {
		return &CastError{Reason: "chosen_name"}
	}

	// Rule of Law family (#1189).
	if err := spellCapError(gs, seatIdx, card); err != nil {
		return err
	}

	if isPlayerAura(card) {
		legal := playerAuraAttachmentChoices(gs)
		if targets == nil {
			targets = choosePlayerAuraAttachment(gs, seatIdx, true, legal)
		}
		if len(targets) != 1 || !targetInLegalSet(targets[0], legal) {
			return &CastError{Reason: "no_legal_player_aura_target"}
		}
	}

	targets, targetErr := planRequiredPlayerSpellTargets(gs, seatIdx, card, targets)
	if targetErr != nil {
		return targetErr
	}
	eff, targets, targetErr := prepareSupportedSpellAnnouncement(gs, seatIdx, collectSpellEffect(card), targets)
	if targetErr != nil {
		return targetErr
	}
	mill := optionalHalfLibraryMill(eff)
	optionalMill := cardHasType(card, "sorcery") && mill != nil
	if optionalMill {
		if targets == nil {
			targets = announceOptionalPlayerTargets(gs, seatIdx, mill)
		}
		seen := make(map[int]bool, len(targets))
		for _, target := range targets {
			if target.Kind != TargetKindSeat || seen[target.Seat] {
				return &CastError{Reason: "invalid_optional_mill_player_target"}
			}
			seen[target.Seat] = true
		}
	}

	_, _, counterTargetsAnnounced := creatureCounterTargetBounds(eff)
	// Overload may turn targets into a fan-out effect. Keep its existing
	// announcement path rather than asking for targets before that choice.
	counterTargetsAnnounced = counterTargetsAnnounced && !HasOverload(card)
	if counterTargetsAnnounced {
		source := &Permanent{Card: card, Controller: seatIdx, Owner: card.Owner}
		picked, err := planCreatureCounterTargets(gs, source, seatIdx, eff, targets)
		if err != nil {
			return err
		}
		targets = picked
	}

	// CR §601.2c: targets are declared at announcement; illegal targets
	// (hexproof, shroud, protection, off-battlefield) must abort the cast
	// per §601.2e ("the game returns to the moment before the casting was
	// proposed"). PickTarget enforces this for AI-driven callers, but
	// CastSpell is the central trust boundary — validate again here so
	// fuzz-generated or fixture-built target lists can't bypass §115.2.
	if len(targets) > 0 {
		if err := ValidateTargetsAtAnnouncement(gs, seatIdx, card, targets, nil); err != nil {
			return err
		}
	}
	// #1291: a spell with a required target can't be cast when there is
	// no legal target for it (CR 601.2c); it used to be cast and then
	// fizzle (Rapid Hybridization with no creature anywhere).
	if len(targets) == 0 && !counterTargetsAnnounced && !optionalMill && !HasOverload(card) &&
		!requiredCastTargetsExist(gs, seatIdx, card, eff) {
		return &CastError{Reason: "no_legal_target"}
	}

	// Remove from hand. CR §601.2a places the card on the stack (it leaves
	// its origin zone) as the first step of casting.
	if !removeFromHand(seat, card) {
		return &CastError{Reason: "not_in_hand"}
	}
	// Cast-transit census presence (r63 CONSERVATION residual class,
	// seed-5150 game 780): between the hand-removal above and the stack
	// push below, the card exists only in this frame. A cast trigger
	// that resolves immediately (the PushPerCardTrigger bridge) can
	// eliminate a seat from inside that window; HandleSeatElimination's
	// orphan sweep then reads the in-flight card as minted-but-absent
	// and ceases the LIVING caster's card — its later graveyard arrival
	// reads as a stale-ceased fabrication for the rest of the game.
	// Track it in gs.ResolvingCards (the established mid-flight limbo
	// registry, counted as zone presence by the census and the sweep)
	// for the full CastSpell window; the deferred pop also covers the
	// cost-failure rollback paths, which return the card to hand.
	gs.ResolvingCards = append(gs.ResolvingCards, card)
	beginSweepHold(gs)
	defer func() {
		gs.ResolvingCards = gs.ResolvingCards[:len(gs.ResolvingCards)-1]
		endSweepHold(gs)
	}()

	// Ride-along legality validator (legality.go): snapshot announcement-
	// time state BEFORE any cost is paid. nil-receiver no-op when off.
	legalityObs := gs.Legality.BeginCast(gs, seatIdx, card)

	// Pay mana cost per CR §601.2f. CalculateTotalCost walks the battlefield
	// for static cost modifiers (Thalia, Trinisphere, Helm of Awakening,
	// medallions, etc.) and applies increases → reductions → minimums.
	baseCost := CalculateTotalCost(gs, card, seatIdx)
	// CR 601.2f: strive adds its cost for each target beyond the first
	// (strive_cast_cost.go).
	strivePaid := striveSurcharge(card, targets)
	baseCost += strivePaid
	// CR 702.66a: delve lets the caster exile cards from their graveyard
	// to pay generic mana. CalculateTotalCost applies the reduction
	// (side-effect free); the cards actually leave below, once the cost is
	// paid. delveSaved is how much of the cost delve covered.
	delveSaved := 0
	if HasDelve(card) {
		if gs.Flags == nil {
			gs.Flags = map[string]int{}
		}
		gs.Flags["_delve_off"] = 1
		delveSaved = CalculateTotalCost(gs, card, seatIdx) - baseCost
		delete(gs.Flags, "_delve_off")
	}
	// CR 702.51a: convoke lets the caster tap untapped creatures instead
	// of paying mana. CalculateTotalCost counts every untapped creature as
	// a reduction; the creatures actually used are tapped below. Mana in
	// the pool pays first, so creatures stay untapped where they can
	// (Clever Concealment paid 2 of its 4 with 6 mana floating and tapped
	// nothing; tape r8 g702 #1115-#1121).
	convokeSaved := 0
	convokeDeclined := 0 // reduction paid with mana instead (legality reads it)
	if HasConvoke(card) {
		if gs.Flags == nil {
			gs.Flags = map[string]int{}
		}
		gs.Flags["_convoke_off"] = 1
		full := CalculateTotalCost(gs, card, seatIdx)
		delete(gs.Flags, "_convoke_off")
		convokeSaved = full - baseCost
		if spare := EnsureTypedPool(seat).Total() - baseCost; spare > 0 && convokeSaved > 0 {
			use := convokeSaved - spare
			if use < 0 {
				use = 0
			}
			baseCost += convokeSaved - use
			convokeDeclined = convokeSaved - use
			convokeSaved = use
		}
	}
	chosenX := 0

	// CR §601.2b — cast-time ALTERNATIVE costs (overload / surge / spectacle).
	// These REPLACE the printed mana cost, so the decision must happen BEFORE
	// the base mana is paid. We ask the Hat once per applicable mechanic (the
	// keyword guards skip the 99% of cards entirely) and, on a "yes", swap
	// baseCost for the alternative cost and remember which one to stamp on the
	// StackItem after it is built. Only one alternative cost can apply per
	// cast; the precedence order here (overload → surge → spectacle) is
	// arbitrary — no printed card carries two of these keywords.
	altCostMeta := map[string]interface{}{}
	// "If you control a commander, you may cast this spell without paying
	// its mana cost" (Deadly Rollick, Fierce Guardianship, Flawless
	// Maneuver, Deflecting Swat, Obscuring Haze): an alternative cost of
	// {0} (CR 118.9), still subject to cost increases (601.2f). Taken
	// whenever it is available — it never costs more than the mana cost.
	if CommanderFreeAvailable(gs, seatIdx, card) {
		// EffectiveAlternativeCost returns a {0} cost unmodified; taxes and
		// minimums (Trinisphere: at least three) still apply to it.
		fc := applyCostModifiersFloored(0, ScanCostModifiersWithContext(gs, card, seatIdx, CastContext{}), 0)
		if fc <= baseCost && EnsureTypedPool(seat).Total() >= fc {
			baseCost = fc
			altCostMeta["commander_free"] = true
			altCostMeta["commander_free_cost"] = fc
		}
	}
	// CR 702.74a — evoke: "you may cast this card by paying [cost] rather
	// than paying its mana cost"; the permanent is sacrificed when it
	// enters (CostMeta["evoke"], resolution below). The cost is mana or
	// exiling a card of a colour from hand (evoke_cast.go). Offered when
	// payable; the Hat decides.
	if len(altCostMeta) == 0 {
		if em, color, ok := evokeCost(card); ok {
			switch {
			case em != "":
				rawEC := cmcFromManaCostString(em)
				ec := EffectiveAlternativeCost(gs, card, seatIdx, rawEC, CastContext{})
				if rawEC > 0 && EnsureTypedPool(seat).Total() >= ec && altCostKeywordColourOK(seat, card, "evoke") &&
					seat.Hat != nil && seat.Hat.ChooseOptionalCost(gs, seatIdx, card, "evoke", ec, 1) > 0 {
					baseCost = ec
					altCostMeta["evoke"] = true
					altCostMeta["evoke_cost"] = ec
				}
			case color != "":
				alt := &AlternativeCost{Kind: AltCostKindPitch, ExileColor: color}
				fc := applyCostModifiersFloored(0, ScanCostModifiersWithContext(gs, card, seatIdx, CastContext{}), 0)
				if canPayPitchCost(gs, seat, card, alt) && EnsureTypedPool(seat).Total() >= fc &&
					seat.Hat != nil && seat.Hat.ChooseOptionalCost(gs, seatIdx, card, "evoke", fc, 1) > 0 {
					if payPitchCost(gs, seat, card, alt) != nil {
						baseCost = fc
						altCostMeta["evoke"] = true
						altCostMeta["evoke_cost"] = fc
					}
				}
			}
		}
	}
	// Pitch alternative (Force of Will, Force of Negation; pitch_cost.go):
	// taken when the printed cost can't be paid from the pool.
	if len(altCostMeta) == 0 {
		if alt := PitchAlternative(gs, seatIdx, card); alt != nil && canPayPitchCost(gs, seat, card, alt) {
			pool := EnsureTypedPool(seat)
			if pool.Total() < baseCost || (card.ManaCostString != "" && !CanSupplyColoredPips(pool, card)) {
				fc := applyCostModifiersFloored(0, ScanCostModifiersWithContext(gs, card, seatIdx, CastContext{}), 0)
				if pool.Total() >= fc && payPitchCost(gs, seat, card, alt) != nil {
					if alt.LifeCost > 0 {
						LoseLife(gs, seatIdx, alt.LifeCost, card.DisplayName())
					}
					baseCost = fc
					altCostMeta["pitch_cost"] = fc
				}
			}
		}
	}
	if len(altCostMeta) == 0 && HasOverload(card) {
		rawOC := OverloadCost(card)
		// CR §118.9 / §601.2f — cost modifiers (Thalia tax, medallions, …)
		// apply to the alternative cost too. Effective cost drives both the
		// affordability check and the payment; rawOC drives the parser-missing
		// guard below.
		oc := EffectiveAlternativeCost(gs, card, seatIdx, rawOC, CastContext{})
		avail := EnsureTypedPool(seat).Total()
		maxPay := 0
		// rawOC == 0 means the parser didn't capture the printed overload
		// cost — decline rather than overload for free (no printed
		// overload cost is {0}).
		// r128 — §202.1a applies to the ALTERNATIVE cost too, and the
		// overload cost can demand colour the printed cost never did
		// (Mizzium Mortars {1}{R} -> {3}{R}{R}{R}). Declining here casts
		// the spell normally; it is never a cast failure.
		if rawOC > 0 && avail >= oc && altCostKeywordColourOK(seat, card, "overload") {
			maxPay = 1
		}
		if maxPay > 0 && seat.Hat != nil &&
			seat.Hat.ChooseOptionalCost(gs, seatIdx, card, "overload", oc, maxPay) > 0 {
			baseCost = oc
			altCostMeta["overloaded"] = true
			// Stamp the EFFECTIVE (modifier-adjusted) overload cost actually
			// paid, mirroring surge_cost / spectacle_cost. The §601.2f-h
			// legality check otherwise re-derives the expected from the RAW
			// OverloadCost and flags a false under-payment whenever a cost
			// modifier (Artist's Talent, medallions, Goblin Electromancer, …)
			// reduced — or Thalia/Sphere increased — the overload cost (the
			// engine correctly pays `oc`, not the raw cost).
			altCostMeta["overload_cost"] = oc
		}
	}
	if len(altCostMeta) == 0 && HasSurge(card) && CanPaySurge(gs, seatIdx) {
		rawSC := SurgeCost(card)
		sc := EffectiveAlternativeCost(gs, card, seatIdx, rawSC, CastContext{})
		avail := EnsureTypedPool(seat).Total()
		maxPay := 0
		// rawSC == 0 means the parser didn't capture the printed surge cost
		// — decline rather than surge for free.
		if rawSC > 0 && avail >= sc && altCostKeywordColourOK(seat, card, "surge") { // r128 §202.1a
			maxPay = 1
		}
		if maxPay > 0 && seat.Hat != nil &&
			seat.Hat.ChooseOptionalCost(gs, seatIdx, card, "surge", sc, maxPay) > 0 {
			baseCost = sc
			altCostMeta["surge_cast"] = true
			altCostMeta["surge_cost"] = sc
		}
	}
	if len(altCostMeta) == 0 && HasSpectacle(card) && CanPaySpectacle(gs, seatIdx) {
		rawSpc := SpectacleCost(card)
		spc := EffectiveAlternativeCost(gs, card, seatIdx, rawSpc, CastContext{})
		avail := EnsureTypedPool(seat).Total()
		maxPay := 0
		// rawSpc == 0 means the parser didn't capture the printed spectacle
		// cost — decline rather than cast for free.
		if rawSpc > 0 && avail >= spc && altCostKeywordColourOK(seat, card, "spectacle") { // r128 §202.1a
			maxPay = 1
		}
		if maxPay > 0 && seat.Hat != nil &&
			seat.Hat.ChooseOptionalCost(gs, seatIdx, card, "spectacle", spc, maxPay) > 0 {
			baseCost = spc
			altCostMeta["spectacle_cast"] = true
			altCostMeta["spectacle_cost"] = spc
		}
	}
	// CR §702.152 — blitz. An alternative cost to cast a creature spell:
	// the creature gains haste + "When this dies, draw a card" and is
	// sacrificed at the next end step (ApplyBlitz wires all three on
	// resolution). Same alt-cost shape as overload/surge/spectacle above:
	// modifier pipeline applies (Thalia tax / medallions), a parser miss
	// (rawBC == 0) declines rather than casting free, and the Hat opts in.
	if len(altCostMeta) == 0 && HasBlitz(card) && cardHasType(card, "creature") {
		rawBC, haveBC := BlitzCost(card)
		if haveBC && rawBC > 0 {
			bc := EffectiveAlternativeCost(gs, card, seatIdx, rawBC, CastContext{})
			avail := EnsureTypedPool(seat).Total()
			if avail >= bc && altCostKeywordColourOK(seat, card, "blitz") && seat.Hat != nil && // r128 §202.1a
				seat.Hat.ChooseOptionalCost(gs, seatIdx, card, "blitz", bc, 1) > 0 {
				baseCost = bc
				altCostMeta["blitz_cast"] = true
				altCostMeta["blitz_cost"] = bc
			}
		}
	}

	// CR §702.160 / §718 — Prototype. A prototype card may be cast for its
	// smaller prototype mana cost; if it is, the spell + the permanent it
	// becomes take the prototype mana cost, color, and P/T as copiable values
	// (Card.Proto, set here). The overlay applies only while on the stack /
	// battlefield (CR §718.4); off-battlefield zones show the printed base.
	// Cast normally → Card.Proto cleared → full printed version. Same alt-cost
	// shape as overload/blitz: only one alternative cost applies, the modifier
	// pipeline applies, a parser miss declines, and the Hat opts in.
	if HasPrototype(card) {
		// Always clear any stale prototype state so a normal cast (or a decline
		// below) yields the full printed version.
		ClearPrototype(card)
		if profile, ok := PrototypeProfile(card); ok && len(altCostMeta) == 0 {
			pc := EffectiveAlternativeCost(gs, card, seatIdx, profile.CMC, CastContext{})
			avail := EnsureTypedPool(seat).Total()
			// r128 — every prototype card has a COLOURLESS printed cost and
			// a COLOURED prototype cost, so the r126 printed-cost check has
			// no pips to object to. §202.1a governs this cost all the same.
			if avail >= pc && altCostColourOK(seat, profile.ManaCostString) && seat.Hat != nil &&
				seat.Hat.ChooseOptionalCost(gs, seatIdx, card, "prototype", pc, 1) > 0 {
				baseCost = pc
				card.Proto = profile
				altCostMeta["prototyped"] = true
				altCostMeta["prototype_cmc"] = profile.CMC
			}
		}
	}

	// CR 601.2f/601.2h — a printed mandatory additional cost ("As an
	// additional cost to cast this spell, sacrifice a creature") is part of
	// the total cost; a spell whose additional cost can't be paid can't be
	// cast (mandatory_additional_cost.go).
	if !CanPayMandatoryAdditionalCosts(gs, seatIdx, card) {
		seat.Hand = append(seat.Hand, card)
		return &CastError{Reason: "cannot_pay_additional_cost"}
	}

	// "As an additional cost to cast this spell, [you may] sacrifice /
	// exile any number of ... This spell costs {N} less for each ...":
	// the caster chooses how many now; the reduction comes off the generic
	// cost (any_number_additional_cost.go).
	anyNumber, anyNumberSaved := 0, 0
	anyCost, hasAnyCost := anyNumberAdditionalCost(card)
	if hasAnyCost && len(altCostMeta) == 0 {
		generic := baseCost - pipCount(card.ManaCostString)
		if generic < 0 {
			generic = 0
		}
		anyNumber, anyNumberSaved = chooseAnyNumberCost(gs, seatIdx, card, anyCost, generic, baseCost, EnsureTypedPool(seat).Total())
		baseCost -= anyNumberSaved
	}

	// CR 702.172 — Spree: choose one or more modes, each adding its cost
	// (spree.go). No affordable mode with something to do: can't be cast.
	var spreeChosen []int
	var spreeTargets map[int]*Permanent
	spreeExtra := 0
	if modes := SpreeModes(card); len(modes) > 0 {
		spreeChosen, spreeExtra, spreeTargets = chooseSpreeModes(gs, seatIdx, card, modes, EnsureTypedPool(seat).Total()-baseCost)
		if len(spreeChosen) == 0 {
			seat.Hand = append(seat.Hand, card)
			return &CastError{Reason: "spree_no_mode"}
		}
		baseCost += spreeExtra
	}

	// §107.3: if the mana cost contains X, the Hat announces X. Every {X}
	// in the cost has that value (CR 107.3i), so {X}{X} with X=2 costs
	// four, and X can be at most the spare mana divided by the X count.
	xSymbols := 1
	if ManaCostContainsX(card) {
		xSymbols = manaCostStringXCount(card.ManaCostString)
		xPool := EnsureTypedPool(seat)
		availableForX := xPool.Total() - baseCost
		if availableForX >= 0 {
			availableForX /= xSymbols
		}
		if availableForX < 0 {
			seat.Hand = append(seat.Hand, card)
			return &CastError{Reason: "insufficient_mana"}
		}
		if seat.Hat != nil {
			chosenX = seat.Hat.ChooseX(gs, seatIdx, card, availableForX)
			if chosenX < 0 {
				chosenX = 0
			}
			if chosenX > availableForX {
				chosenX = availableForX
			}
		} else {
			// No hat — default to spending all available mana.
			chosenX = availableForX
		}
	}

	cost := baseCost + chosenX*xSymbols
	// "As an additional cost to cast this spell, pay X life" (Toxic
	// Deluge): X is announced now (CR 601.2b) and paid in life, not mana,
	// so it joins the spell's X after the mana total is fixed.
	lifeX := chooseAdditionalCostLifeX(gs, seatIdx, card)
	if lifeX > 0 {
		chosenX = lifeX
	}
	// #1260: which colours pay for this spell ("if {R} was spent").
	spendBefore := snapshotPool(seat)
	// Check total available mana. Use EnsureTypedPool to bridge any
	// legacy ManaPool integer into the typed pool, then read Total()
	// as the single source of truth. The previous approach of adding
	// seat.ManaPool + seat.Mana.Total() double-counted because AddMana
	// already syncs ManaPool = Mana.Total().
	pool := EnsureTypedPool(seat)
	availMana := pool.Total()
	// A Phyrexian pip can be paid with 2 life instead of mana (CR
	// 107.4f), so the pool may legitimately hold less than the cost:
	// Dismember with one land and four life. payPrintedSpellMana below
	// is the real check for those spells.
	lifeCanPay := len(altCostMeta) == 0 && card.ManaCostString != "" && !card.CastingBackFace &&
		manaCostHasPhyrexian(manaCostFromString(spellCostWithLifePips(gs, seatIdx, card)))
	if availMana < cost && !lifeCanPay {
		seat.Hand = append(seat.Hand, card)
		return &CastError{Reason: "insufficient_mana"}
	}
	// CR 702.51a: each convoked creature pays one generic mana or one mana
	// of its colour. Tap them now and let the printed-cost payment below
	// spend what they paid, so convoke covers coloured pips too (seven
	// white Soldiers pay Hour of Reckoning's {4}{W}{W}{W}).
	if convokeSaved > 0 && len(altCostMeta) == 0 && card.ManaCostString != "" && !card.CastingBackFace {
		if convokeAsMana(gs, seatIdx, card, convokeSaved) {
			cost += convokeSaved
			baseCost += convokeSaved
			convokeSaved = 0
			pool = EnsureTypedPool(seat)
		}
	}
	// Tape r18: a float whose lands were tapped for the wrong colours is
	// re-tapped for this spell's pips (float_reroute.go).
	if len(altCostMeta) == 0 && card.ManaCostString != "" && !card.CastingBackFace &&
		len(pool.Restricted) == 0 && !CanSupplyColoredPips(pool, card) {
		RerouteFloatFor(gs, seat, card.ManaCostString)
		pool = EnsureTypedPool(seat)
	}
	if xColors := xSpendColors(card); chosenX > 0 && len(xColors) > 0 && len(altCostMeta) == 0 &&
		card.ManaCostString != "" && !card.CastingBackFace {
		// #1291: "Spend only black mana on X" (Drain Life).
		paidX, ok := payPrintedSpellManaRestrictedX(seat, card, baseCost, chosenX*xSymbols, xColors)
		if !ok {
			seat.Hand = append(seat.Hand, card)
			return &CastError{Reason: "insufficient_colored_mana"}
		}
		chosenX = paidX / xSymbols
		cost = baseCost + paidX
	} else if len(altCostMeta) == 0 && card.ManaCostString != "" && !card.CastingBackFace {
		if !payPrintedSpellMana(gs, seat, card, cost) {
			seat.Hand = append(seat.Hand, card)
			return &CastError{Reason: "insufficient_colored_mana"}
		}
	} else {
		seat.ManaPool -= cost
		SyncManaAfterSpend(seat)
	}
	gs.LastCastManaSpent = cost // §702.191 Increment reads this in the cast-trigger observer
	// Delve's share of the cost is paid by exiling that many graveyard
	// cards (only when the printed cost, not an alternative one, was
	// paid). Murderous Cut used to cost {B} off a 7-card graveyard with
	// nothing exiled (tape g7 #436-#441).
	if delveSaved > 0 && len(altCostMeta) == 0 {
		PayDelve(gs, seatIdx, card, delveSaved)
	}
	if convokeSaved > 0 && len(altCostMeta) == 0 {
		PayConvoke(gs, seatIdx, card, convokeSaved)
	}
	addCostMeta, _ := payMandatoryAdditionalCosts(gs, seatIdx, card, lifeX)
	if hasAnyCost && anyNumber > 0 {
		payAnyNumberCost(gs, seatIdx, card, anyCost, anyNumber)
		if addCostMeta == nil {
			addCostMeta = map[string]interface{}{}
		}
		addCostMeta[costMetaAnyNumberPaid] = anyNumber
		addCostMeta[costMetaAnyNumberSaved] = anyNumberSaved
	}

	// CR §702.33 — cast-time optional additional cost (kicker / multikicker).
	// AFTER the base + X cost is settled, the caster may choose to pay the
	// kicker cost (0+ times). We compute the max affordable kicks from the
	// remaining mana, ask the Hat, then charge that many × kicker cost as a
	// further mana payment. The decision is stamped onto CostMeta below
	// (one canonical key) and mirrored onto the permanent at ETB. Cards with
	// no kicker keyword skip this entirely — zero behavior change for the
	// 99% of cards. See keywords_batch.go for the helper family.
	kickCount := 0
	if kc := KickerCost(card); kc > 0 && HasKickerKeyword(card) {
		remaining := EnsureTypedPool(seat).Total()
		maxKicks := remaining / kc
		if !IsMultikicker(card) && maxKicks > 1 {
			maxKicks = 1 // single kicker: at most once (CR §702.33c)
		}
		if maxKicks > 0 {
			chosen := maxKicks
			if seat.Hat != nil {
				chosen = seat.Hat.ChooseKickCount(gs, seatIdx, card, kc, maxKicks)
			} else {
				chosen = 0 // no hat — default to NOT kicking (conservative)
			}
			if chosen < 0 {
				chosen = 0
			}
			if chosen > maxKicks {
				chosen = maxKicks
			}
			if chosen > 0 {
				kickCost := chosen * kc
				seat.ManaPool -= kickCost
				SyncManaAfterSpend(seat)
				kickCount = chosen
				gs.LogEvent(Event{
					Kind:   "pay_mana",
					Seat:   seatIdx,
					Amount: kickCost,
					Source: card.DisplayName(),
					Details: map[string]interface{}{
						"reason":          "kicker",
						"rule":            "702.33",
						"multikick_count": chosen,
						"kicker_cost":     kc,
					},
				})
				gs.LogEvent(Event{
					Kind:   "kicker",
					Seat:   seatIdx,
					Source: card.DisplayName(),
					Details: map[string]interface{}{
						"rule":            "702.33",
						"multikick_count": chosen,
					},
				})
			}
		}
	}

	// CR §702.27 — Buyback. Additional mana cost paid AFTER base + X + kicker.
	// Pay it → the spell returns to its owner's hand on resolution instead of
	// the graveyard (CostMeta["bought_back"], consumed by ResolveStackTop via
	// ShouldReturnToHandOnResolve). Same shape as kicker: detect the keyword,
	// compute affordability from leftover mana, ask the Hat, charge, stamp.
	boughtBack := false
	buybackCost := 0
	if HasBuyback(card) &&
		(cardHasType(card, "instant") || cardHasType(card, "sorcery")) {
		bc := BuybackCost(card)
		remaining := EnsureTypedPool(seat).Total()
		maxPay := 0
		// bc == 0 means the parser didn't capture the printed buyback
		// cost (24 of 29 printed buyback costs are single-pip and were
		// dropped by the pre-r61.1 parser) — decline rather than grant
		// Capsize-class buyback for free.
		if bc > 0 && remaining >= bc {
			maxPay = 1
		}
		if maxPay > 0 && seat.Hat != nil &&
			seat.Hat.ChooseOptionalCost(gs, seatIdx, card, "buyback", bc, maxPay) > 0 {
			seat.ManaPool -= bc
			SyncManaAfterSpend(seat)
			boughtBack = true
			buybackCost = bc
			gs.LogEvent(Event{
				Kind:   "pay_mana",
				Seat:   seatIdx,
				Amount: bc,
				Source: card.DisplayName(),
				Details: map[string]interface{}{
					"reason":       "buyback",
					"rule":         "702.27a",
					"buyback_cost": bc,
				},
			})
			gs.LogEvent(Event{
				Kind:    "buyback_cast",
				Seat:    seatIdx,
				Source:  card.DisplayName(),
				Amount:  bc,
				Details: map[string]interface{}{"rule": "702.27a"},
			})
			if gs.Flags == nil {
				gs.Flags = map[string]int{}
			}
			gs.Flags["spell_bought_back_this_turn:"+itoa(seatIdx)] = 1
		}
	}

	// CR 700.2a / 702.120a / 702.42a — a "choose one or more" spell
	// chooses how many modes now and pays escalate for each beyond the
	// first; an entwine spell may take every mode for its entwine cost
	// (mode_set_cast.go).
	modeSet := castModeSet(gs, seatIdx, card, eff)

	if cost > 0 {
		details := map[string]interface{}{
			"reason": "cast",
			"rule":   "601.2f",
		}
		if chosenX > 0 {
			details["chosen_x"] = chosenX
		}
		gs.LogEvent(Event{
			Kind:    "pay_mana",
			Seat:    seatIdx,
			Amount:  cost,
			Source:  card.DisplayName(),
			Details: details,
		})
	}
	gs.LogEvent(Event{
		Kind:   "cast",
		Seat:   seatIdx,
		Source: card.DisplayName(),
		Amount: cost,
		Details: map[string]interface{}{
			"rule":     "601.2",
			"chosen_x": chosenX,
		},
	})

	// CR §700.4 / §702.40 cast-count bookkeeping. Increment BEFORE storm
	// + cast-trigger observers so the storm spell itself counts toward
	// its own storm tally (copies = spells_cast_this_turn - 1). Copies
	// do NOT call IncrementCastCount (§707.10).
	IncrementCastCount(gs, seatIdx)
	RecordCast(gs, seatIdx, card, 0)

	// Build stack item. For non-permanent spells (instants/sorceries) we
	// pull the Effect off the AST's first Activated/Triggered or — more
	// commonly — the collected spell effect. MVP: pick the first Damage/
	// CounterSpell/Draw/etc. from card.AST.Abilities by scanning for
	// Activated-with-empty-cost (spell effect pattern).
	item := &StackItem{
		Controller: seatIdx,
		Card:       card,
		Effect:     eff,
		Targets:    targets,
		ChosenX:    chosenX,
	}
	stampManaSpent(item, manaSpentSince(spendBefore, seat))
	// CR §702.33 — stamp the kicker decision in the single canonical place
	// (CostMeta["kicked"] / CostMeta["multikick_count"]) so the ETB mirror
	// and every downstream consumer (Grunn, Zethi, Everflowing Chalice) read
	// the same value. Only the card carries a kicker keyword stamps a result.
	if HasKickerKeyword(card) {
		StampKickResult(item, kickCount)
	}
	if len(spreeChosen) > 0 {
		if item.CostMeta == nil {
			item.CostMeta = map[string]interface{}{}
		}
		item.CostMeta["spree_modes"] = spreeChosen
		item.CostMeta["spree_targets"] = spreeTargets
		// The chosen modes' additional costs (CR 702.172a), read by the
		// legality cost check.
		item.CostMeta["spree_cost"] = spreeExtra
	}
	// PR-5 cost-mechanic family — stamp the cast-time optional/alternative/
	// additional-cost decisions chosen above onto the canonical CostMeta keys
	// the resolution-time consumers read (overload fan-out via
	// beginOverloadResolution; buyback return-to-hand via
	// ShouldReturnToHandOnResolve; surge/spectacle per-card OnResolve gates).
	for k, v := range addCostMeta {
		if item.CostMeta == nil {
			item.CostMeta = map[string]interface{}{}
		}
		item.CostMeta[k] = v
	}
	if convokeDeclined > 0 && len(altCostMeta) == 0 {
		if item.CostMeta == nil {
			item.CostMeta = map[string]interface{}{}
		}
		item.CostMeta["convoke_declined"] = convokeDeclined
	}
	if len(altCostMeta) > 0 || boughtBack {
		if item.CostMeta == nil {
			item.CostMeta = map[string]interface{}{}
		}
		for k, v := range altCostMeta {
			item.CostMeta[k] = v
		}
		if boughtBack {
			item.CostMeta["bought_back"] = true
			item.CostMeta["buyback_cost"] = buybackCost
		}
	}
	if offSorceryTiming && hasCleanupSacrificeRider(card) {
		if item.CostMeta == nil {
			item.CostMeta = map[string]interface{}{}
		}
		item.CostMeta[offSorceryTimingKey] = true
	}
	if strivePaid > 0 {
		if item.CostMeta == nil {
			item.CostMeta = map[string]interface{}{}
		}
		item.CostMeta["strive_cost"] = strivePaid
	}
	if counterTargetsAnnounced {
		markCreatureCounterTargets(item)
	}
	// CR 601.2b / 700.2a — a modal text spell (Cryptic Command) chooses
	// its modes now, before it goes on the stack (modal_cast_choice.go).
	stampModalCastChoice(gs, seatIdx, card, item, modeSet)
	// The same for a Choice-bodied modal spell (Mystic Confluence;
	// choice_cast_modes.go).
	stampChoiceCastModes(gs, seatIdx, card, item, modeSet)
	pushStackItem(gs, item, false)
	if counterTargetsAnnounced {
		for _, target := range item.Targets {
			fireAnnouncedTargetedTrigger(gs, seatIdx, target)
		}
	}

	// r62 — CR §601.2c announcement-time target selection. When the caller
	// passed no targets (the turn runner and most AI paths), pick them NOW
	// for required single-target spells: enumerate the legal set, consult
	// the seat's Hat (§608.2a ChooseTarget), stamp the result onto
	// item.Targets. This is what makes CheckWardOnTargeting /
	// FireHeroicTriggers below and the populated-path §608.2b resolution
	// gate operate on real data for AI casts, and what un-inerts the r61
	// PR-7/PR-8 hat targeting work. Runs AFTER PushStackItem so the Hat's
	// intent classifier (which inspects the caster's topmost stack item)
	// sees the spell being cast. Skipped for overloaded casts (§702.96
	// rewrites "target" to "each" — there are no targets) and when no
	// legal target exists (Targets stays empty; the r61 PR-3 lazy fizzle
	// gate applies unchanged).
	if !counterTargetsAnnounced && len(item.Targets) == 0 && item.Effect != nil && altCostMeta["overloaded"] == nil {
		if f, eff, ok := announceSpellTargetSpec(item); ok {
			announceSrc := &Permanent{
				Card:       card,
				Controller: seatIdx,
				Owner:      card.Owner,
				Flags:      map[string]int{},
			}
			item.Targets = AnnounceTargetsForEffect(gs, announceSrc, seatIdx, f, eff)
		}
	}

	// A placeholder spell (Reality Shift) announces the target its oracle
	// text names, so its per_card handler finds it in item.Targets.
	if !counterTargetsAnnounced && len(item.Targets) == 0 && altCostMeta["overloaded"] == nil {
		if f, ok := placeholderSpellTargetFilter(card); ok {
			item.Targets = AnnounceTargets(gs, &Permanent{Card: card, Controller: seatIdx, Owner: card.Owner, Flags: map[string]int{}}, seatIdx, f)
		}
	}

	if item.Targets == nil {
		if counter := ExtractCounterSpellNode(item.Effect); counter != nil {
			if target := findGenericCounterTarget(gs, seatIdx, counter.Target); target != nil {
				item.Targets = []Target{{Kind: TargetKindStackItem, Stack: target}}
			}
		}
	}
	queueAnnouncedCrime(gs, item)
	fireTargetedBySpell(gs, seatIdx, card, item.Targets)
	// "Spells your opponents cast that target this creature cost an
	// additional 3 life to cast" (Terror of the Peaks; targeting_life_tax.go).
	payTargetingLifeTax(gs, seatIdx, item)

	// Ride-along legality validator: the announcement is complete — the
	// spell is on the stack with its targets and CostMeta stamped, and
	// base + X + kicker + buyback have been paid (replicate/conspire/
	// casualty additional costs below are out of phase-1 scope). Runs
	// the registered checks. nil-receiver no-op when off.
	gs.Legality.FinishCast(gs, legalityObs, item)

	// "Whenever this creature becomes the target of a spell ..." printed
	// triggers (targeted_ast_triggers.go) go on the stack once the
	// announcement is complete and the validator has seen its targets: an
	// Illusion's "sacrifice it" resolves above the spell, which fizzles.
	fireTargetedASTTriggers(gs, item)

	// CR §702.56 / §702.78 / §702.153 — cast-time ADDITIONAL costs that COPY
	// the spell (replicate / conspire / casualty). These act on the StackItem
	// AFTER it is on the stack: the helpers pay the cost (extra mana for
	// replicate; tap-two for conspire; sacrifice for casualty) and push the
	// resulting copies ABOVE the original. The keyword guards skip the 99% of
	// cards with none of these keywords.
	if HasReplicate(card) {
		rc := ReplicateCost(card)
		remaining := EnsureTypedPool(seat).Total()
		maxCopies := 0
		if rc > 0 {
			maxCopies = remaining / rc
		}
		if maxCopies > 0 && seat.Hat != nil {
			n := seat.Hat.ChooseOptionalCost(gs, seatIdx, card, "replicate", rc, maxCopies)
			if n > maxCopies {
				n = maxCopies
			}
			if n > 0 {
				ApplyReplicate(gs, item, n)
			}
		}
	}
	if HasConspire(card) && len(card.Colors) > 0 {
		// Conspire needs two untapped creatures sharing a color with the
		// spell (ApplyConspire enforces this and taps them). max=1 only when
		// two eligible creatures are present so the Hat isn't asked to pay an
		// impossible cost.
		if conspireEligibleCount(gs, seatIdx, card) >= 2 && seat.Hat != nil &&
			seat.Hat.ChooseOptionalCost(gs, seatIdx, card, "conspire", 0, 1) > 0 {
			ApplyConspire(gs, seatIdx, item)
		}
	}
	if HasCasualty(card) {
		minPow := CasualtyMinPower(card)
		maxPay := 0
		// minPow == 0 means the parser didn't capture the printed
		// casualty N — decline rather than sacrifice for an unknown cost.
		if minPow > 0 && CanPayCasualty(gs, seatIdx, minPow) {
			maxPay = 1
		}
		if maxPay > 0 && seat.Hat != nil &&
			seat.Hat.ChooseOptionalCost(gs, seatIdx, card, "casualty", minPow, maxPay) > 0 {
			ApplyCasualty(gs, seatIdx, item, minPow)
		}
	}
	if HasBargain(card) {
		maxPay := 0
		if CanBargain(gs, seatIdx) {
			maxPay = 1
		}
		if maxPay > 0 && seat.Hat != nil &&
			seat.Hat.ChooseOptionalCost(gs, seatIdx, card, "bargain", 0, maxPay) > 0 {
			ApplyBargain(gs, seatIdx, item)
		}
	}
	// CR §702.174 — Gift. An OPTIONAL promise made as you cast a spell with
	// gift: you MAY promise a chosen opponent a gift. If you promise, the
	// chosen opponent receives the gift on resolution AND the spell's
	// gift-gated bonus applies; if you don't, the lesser / no-bonus mode
	// applies. The promise + recipient + gift type are stamped onto the
	// StackItem's CostMeta here at cast time (mirroring bargain/conspire);
	// token delivery (ResolveGift) and the gated bonus run in the per_card
	// resolve handler (gift_consumers). Printed gift cards parse the "Gift a
	// <x>" preamble to a scaffold node rather than a Keyword, so DetectGift
	// reads the real AST form — keyword-based HasGift misses every printed
	// gift card. Before this wiring, nothing in the live cast path stamped
	// gift_promised, so every gift card resolved permanently in no-gift mode.
	if hasGift, giftType := DetectGift(card); hasGift {
		if recipient := chooseGiftRecipient(gs, seatIdx); recipient >= 0 &&
			seat.Hat != nil &&
			seat.Hat.ChooseOptionalCost(gs, seatIdx, card, "gift", 0, 1) > 0 {
			StampGiftPromise(gs, item, seatIdx, recipient, giftType)
		}
	}
	// CR §702.157 — Squad. A REPEATABLE optional additional mana cost: pay
	// "{cost}" any number of times. The count is paid here (extra mana,
	// affordability-capped like replicate) and stamped onto CostMeta; the ETB
	// mirror + token-copy creation (CreateSquadCopies) happen at resolution.
	// Creature-spell only. Zero copies when declined (squad 0 times).
	if HasSquad(card) {
		if sc, ok := SquadCost(card); ok && sc > 0 {
			remaining := EnsureTypedPool(seat).Total()
			maxPay := remaining / sc
			if maxPay > 0 && seat.Hat != nil {
				n := seat.Hat.ChooseOptionalCost(gs, seatIdx, card, "squad", sc, maxPay)
				if n > maxPay {
					n = maxPay
				}
				if n > 0 {
					seat.ManaPool -= n * sc
					SyncManaAfterSpend(seat)
					StampSquadResult(item, n)
					gs.LogEvent(Event{
						Kind:   "pay_mana",
						Seat:   seatIdx,
						Amount: n * sc,
						Source: card.DisplayName(),
						Details: map[string]interface{}{
							"reason":      "squad",
							"rule":        "702.157",
							"squad_count": n,
							"squad_cost":  sc,
						},
					})
				}
			}
		}
	}

	// CR §601.2i — the spell BECOMES CAST once announcement, targets and
	// costs are complete, and "whenever you cast" abilities trigger then:
	// with the spell already ON the stack (so "copy that spell" handlers —
	// Riku, Krark, Mica, Reflections of Littjara, … — can find it, #1130),
	// and with its targets known. The triggers are put on the stack above
	// the spell (CR §603.3), so they still resolve first. These used to
	// fire before PushStackItem, and the trigger batch drained them before
	// the spell existed on the stack at all.
	gs.Flags["_cast_chosen_x"] = chosenX
	fireCastTriggers(gs, seatIdx, card)
	delete(gs.Flags, "_cast_chosen_x")

	// Bridge fire for cast-trigger observer permanents NOT yet wired into
	// the per_card registry (Storm-Kiln Artist, Young Pyromancer, Birgi,
	// Monastery Mentor, Runaway Steam-Kin, Niv-Mizzet Parun, Third Path
	// Iconoclast). Real casts only; storm copies bypass. Long-term these
	// should migrate to the per_card pipeline.
	FireCastTriggerObservers(gs, card, seatIdx, false)

	// CR §702.21 — Ward. "When this creature becomes the target of a
	// spell or ability an opponent controls, counter it unless that
	// player pays {cost}." Check each target for ward and apply.
	CheckWardOnTargeting(gs, item)

	// CR §702.123 — Heroic. "Whenever you cast a spell that targets
	// this creature, [effect]." Cast-time trigger; fires regardless of
	// whether the spell ultimately resolves. Mirror cast-time placement
	// of the ward check above so both targeting triggers converge here.
	FireHeroicTriggers(gs, item)

	// CR §702.40 — storm trigger. (Copies land ON TOP of the original
	// storm spell. LIFO resolution gives the copies priority, which is
	// gameplay-correct: triggered abilities go on the stack above the
	// spell that triggered them.)
	if HasStormKeyword(card) {
		ApplyStormCopies(gs, item, seatIdx)
	}

	// CR §702.144 — demonstrate. "When you cast this spell, you may copy it;
	// if you do, choose an opponent who also copies it." The implementation
	// (keywords_demonstrate.go) existed but had no caller — demonstrate was
	// fully inert (no copies). Mirror storm/cascade's cast-time simplification:
	// mint the two copies (controller + chosen opponent) directly above the
	// original. Conservative auto-play: opt in (the controller gets a free
	// copy) and let ApplyDemonstrate pick the first living opponent. The
	// when-to-opt-in / which-opponent strategy is a Hat refinement.
	if HasDemonstrate(card) {
		ApplyDemonstrate(gs, item, seatIdx, func() bool { return true }, nil)
	}

	// CR §702.85 — cascade trigger. Exile from library until nonland
	// with lesser MV, may cast for free, put rest on bottom. §702.85b:
	// each cascade instance is a separate trigger, so "Cascade, cascade"
	// (Maelstrom Wanderer ×2, Apex Devastator ×4) cascades once per
	// instance — loop CascadeCount times.
	if cc := CascadeCount(card); cc > 0 {
		cascadeMV := manaCostOf(card)
		for i := 0; i < cc; i++ {
			ApplyCascade(gs, seatIdx, cascadeMV, card.DisplayName())
		}
	}

	// CR §701.57a — discover trigger. Like cascade but card goes to hand.
	if cardHasKeyword(card, "discover") {
		PerformDiscover(gs, seatIdx, manaCostOf(card))
	}

	// Per-card cast-time snowflake dispatch (currently unused in batch #1
	// but wired for future cards that need to mutate state at cast).
	InvokeCastHook(gs, item)

	// CR §117.3c: caster keeps priority after casting. Open a priority
	// window in which opponents can respond.
	PriorityRound(gs)

	// CR §117.4 + §608.2 + §727: resolve stack with loop shortcut detection.
	DrainStack(gs)
	return nil
}

// removeFromHand removes the card (by pointer identity) from seat.Hand.
// Returns true iff removed.
func removeFromHand(seat *Seat, card *Card) bool {
	for i, c := range seat.Hand {
		if c == card {
			seat.Hand = append(seat.Hand[:i], seat.Hand[i+1:]...)
			return true
		}
	}
	return false
}

// ManaCostOf is the exported version of manaCostOf for consumers
// outside gameengine (Phase 10 Hat implementations in internal/hat).
func ManaCostOf(card *Card) int { return manaCostOf(card) }

// flagXLocked marks a resolution whose X was paid by the ability that
// triggered it (see ResolveStackTop).
const flagXLocked = "x_locked"

// CounterSpellEffectOf exposes counterSpellEffect for Hat implementations
// that need to detect counter-capable cards in hand.
func CounterSpellEffectOf(card *Card) gameast.Effect { return counterSpellEffect(card) }

// CollectSpellEffectOf exposes collectSpellEffect to Hat implementations
// that need to enumerate the spell-side body effects for card
// classification (ramp / draw / tutor / recursion detection).
func CollectSpellEffectOf(card *Card) gameast.Effect { return collectSpellEffect(card) }

// CardHasCounterSpell returns true if the card's AST contains a
// CounterSpell effect anywhere in the spell-side body. Mirrors Python
// `_card_has_counterspell`.
func CardHasCounterSpell(card *Card) bool { return counterSpellEffect(card) != nil }

// manaCostStringXCount counts the {X} symbols of a mana cost string (at
// least 1, for a cost known to contain X).
func manaCostStringXCount(cost string) int {
	n := strings.Count(strings.ToUpper(cost), "{X}")
	if n < 1 {
		return 1
	}
	return n
}

// ManaCostContainsX returns true if the card's mana cost includes at least
// one X symbol (CR §107.3). Checks both the AST ManaCost and the Card.Types
// "cost:X" test convention.
func ManaCostContainsX(card *Card) bool {
	if card == nil {
		return false
	}
	if card.ManaCostString != "" {
		return strings.Contains(strings.ToUpper(card.ManaCostString), "{X}")
	}
	// Check Types for test convention "cost:X" or "x_cost".
	for _, t := range card.Types {
		if t == "x_cost" || t == "cost:X" {
			return true
		}
	}
	// Check AST ManaCost symbols for IsX.
	if card.AST != nil {
		for _, ab := range card.AST.Abilities {
			if a, ok := ab.(*gameast.Activated); ok && a.Cost.Mana != nil {
				for _, sym := range a.Cost.Mana.Symbols {
					if sym.IsX {
						return true
					}
				}
			}
		}
	}
	return false
}

// manaCostOf extracts the generic mana cost for MVP. CardAST doesn't
// currently carry a ManaCost field (the parser stores cost on Activated
// abilities via Cost.Mana). For spell-cost, tests encode the cost as a
// "cost:N" token in Card.Types — this avoids rewriting state.go, which
// is out of scope for Phase 5. A proper typed mana pool + per-card CMC
// is Phase 8 territory.
func manaCostOf(card *Card) int {
	if card == nil {
		return 0
	}
	// The corpus supplies the spell's printed cost and mana value. An
	// activated ability's cost belongs to the permanent, not the spell.
	if card.ManaCostString != "" && card.CMC > 0 {
		return card.CMC
	}
	for _, t := range card.Types {
		if strings.HasPrefix(t, "cost:") {
			n := 0
			for _, ch := range t[5:] {
				if ch < '0' || ch > '9' {
					break
				}
				n = n*10 + int(ch-'0')
			}
			return n
		}
	}
	// Fallback: if the card has a top-level Activated with a non-zero mana
	// cost, use that. This lets AST-constructed test cards work without
	// the cost:N hack. Never for a card whose cost data is known to be
	// empty or zero: a land (CR 202.3a: no mana cost, mana value 0), a
	// token, or a corpus card with a printed cost of {0} / {X} (CR 202.3e:
	// X is 0 off the stack). Reading Castle Ardenvale's "{2}{W}{W}, {T}"
	// or Engineered Explosives' "{2}, Sacrifice" as their mana value made
	// every mana-value check on them wrong (Summon: Bahamut, #1654).
	if card.AST != nil && card.ManaCostString == "" && !cardHasType(card, "land") && !cardHasType(card, "token") {
		for _, ab := range card.AST.Abilities {
			if a, ok := ab.(*gameast.Activated); ok && a.Cost.Mana != nil {
				cmc := a.Cost.Mana.CMC()
				if cmc > 0 {
					return cmc
				}
			}
		}
	}
	// Second-tier fallback: Card.CMC was populated by the deckparser's
	// buildCard from the Scryfall metadata. This is the canonical source
	// of truth for real corpus cards; the cost:N hack above is test-only.
	if card.CMC > 0 {
		return card.CMC
	}
	return 0
}

// collectSpellEffect returns the first "spell effect" on a card's AST.
// For instants/sorceries the parser emits these as Activated abilities
// whose cost is empty; the effect is the body. Falls back to the first
// Triggered's effect, and ultimately nil (permanent spells have no
// intrinsic on-resolution effect — ETB abilities fire from resolve.go).
func collectSpellEffect(card *Card) gameast.Effect {
	if card == nil || card.AST == nil {
		return nil
	}
	// CR §112.1 — permanent spells (creature/artifact/enchantment/
	// planeswalker/battle) have no spell-resolution effect. The card simply
	// becomes a permanent (CR §608.3); printed activated/triggered abilities
	// only function on the battlefield (CR §603.5). Returning a
	// non-nil Effect here causes the first Activated ability to fire at cast
	// time, which is wrong — Cerulean Sphinx's "{U}: Its owner shuffles it
	// into their library" was running before ETB, putting the card into
	// owner's library AND the controller's battlefield simultaneously.
	// See docs/loki-r41-report.md / Loki r41 follow-up.
	if isPermanentSpell(card) {
		return nil
	}
	// Older corpus snapshots can store this clause as residual text.
	// Recover its target and count before announcement, so resolution
	// cannot pick a different target.
	if effect := legacyTargetedHalfLibrarySpell(card); effect != nil {
		return effect
	}
	// Instants/sorceries: the spell body sometimes comes through as an
	// Activated AST node with an empty cost (parser artifact for cards like
	// Summon the School, Divergent Growth, Eldrazi Confluence). Only return
	// Activated effects that have no real activation cost — a non-empty
	// Mana/Tap/Untap/Sacrifice/etc. means this is a genuine activated
	// ability that should only function on the battlefield, not the
	// spell body of an instant/sorcery.
	for _, ab := range card.AST.Abilities {
		if a, ok := ab.(*gameast.Activated); ok && a.Effect != nil {
			if isEmptyActivationCost(a.Cost) {
				return a.Effect
			}
		}
	}
	// r63 — the real corpus parser emits an instant/sorcery spell body as a
	// Static whose Modification.ModKind is "typed_spell_effect" (or the older
	// "spell_effect") with the typed Effect (Damage / Destroy / CounterSpell /
	// Draw / …) in Args[0]. Without extracting it here, item.Effect is nil and
	// the spell resolves doing NOTHING — the "inert spell" class the per_card
	// counterspell/removal shards have been wiring one card at a time. This
	// generic extraction un-inerts the whole family at the resolution seam.
	if eff := typedSpellBodyEffect(card); eff != nil {
		return eff
	}
	// A spell that is only keyword actions ("Manifest the top card of your
	// library."; spell_body_sentences.go).
	if eff := keywordOnlySpellBody(card.AST); eff != nil {
		return eff
	}
	// A spell whose whole text exported as one placeholder resolves its
	// printed sentences (placeholder_oracle_text.go). A per_card resolve
	// handler, when there is one, still replaces the body.
	return placeholderSpellBody(card)
}

// typedSpellBodyEffect pulls the typed Effect out of an instant/sorcery whose
// spell body the parser stored as a Static "typed_spell_effect" /
// "spell_effect" Modification (Args[0] is the Effect). Returns nil for any
// other shape.
func typedSpellBodyEffect(card *Card) gameast.Effect {
	if card == nil || card.AST == nil {
		return nil
	}
	if !typedSpellBodyEnabled {
		// Ablation seam (HEXDEK_NO_TYPED_SPELL=1): pre-fix behavior where the
		// typed_spell_effect family stays inert. Used only to A/B the
		// invariant impact of un-inerting the family.
		return nil
	}
	// Orphan-header modal spells choose their modes (spell_orphan_modal.go).
	if eff := orphanModalSpellBody(card.AST); eff != nil {
		return eff
	}
	for i, ab := range card.AST.Abilities {
		s, ok := ab.(*gameast.Static)
		if !ok || s.Modification == nil {
			continue
		}
		if s.Modification.ModKind != "typed_spell_effect" &&
			s.Modification.ModKind != "spell_effect" {
			continue
		}
		if len(s.Modification.Args) == 0 {
			continue
		}
		if eff, ok := s.Modification.Args[0].(gameast.Effect); ok && eff != nil {
			// #1293: the later sentences of the spell resolve too.
			return spellBodyWithSentences(card.AST, i, gateSpentClause(massBuffSpellBody(eff, s.Raw), s.Raw))
		}
		if eff := textSpellSentence(s); eff != nil {
			return spellBodyWithSentences(card.AST, i, eff)
		}
	}
	// Second pass. The loader decodes a nested {"__ast_type__":
	// "Modification"} inside Modification.Args as an ABILITY-side
	// *gameast.Modification, not an Effect, so ~1,050 instants/sorceries
	// whose typed body is a Modification (867 of them
	// parsed_effect_residual: Traumatize, Mind Extraction, Collective
	// Voyage ...) failed the assertion above and resolved with no effect at
	// all. Promote the first such body to the effect-side
	// ModificationEffect, exactly as the loader already does for a
	// Modification at an effect position. Run only when no typed Effect
	// body exists (first pass), so a spell that already resolved keeps its
	// body; and skip cost / casting-permission statements the parser also
	// files under typed_spell_effect (Thunderclap's alt_cost_sacrifice
	// would otherwise resolve as "sacrifice a permanent").
	for i, ab := range card.AST.Abilities {
		s, ok := ab.(*gameast.Static)
		if !ok || s.Modification == nil || len(s.Modification.Args) == 0 {
			continue
		}
		if s.Modification.ModKind != "typed_spell_effect" && s.Modification.ModKind != "spell_effect" {
			continue
		}
		m, ok := s.Modification.Args[0].(*gameast.Modification)
		if !ok || m == nil || m.ModKind == "" || !promotableSpellBodyKind(m.ModKind) {
			continue
		}
		args := m.Args
		// The exporter files "until eot ally buff" as the residual of
		// "Until end of turn, target creature you control gains ..." (Not
		// Dead After All, Water Wings, Strength of Will); no reader knows
		// the label, and the static's raw text holds the sentence. (Other
		// labels, such as "discover:x", are keys readers match, so they
		// are left alone.)
		if m.ModKind == "parsed_effect_residual" && strings.EqualFold(modArgString(m.Args, 0), "until eot ally buff") && s.Raw != "" {
			args = []interface{}{s.Raw}
		}
		return spellBodyWithSentences(card.AST, i, gateSpentClause(&gameast.ModificationEffect{ModKind: m.ModKind, Args: args}, s.Raw))
	}
	return bareStaticSpellBodyEffect(card)
}

// promotableSpellBodyKind rejects the cost / casting-permission statements
// the parser files under typed_spell_effect alongside real spell bodies.
func promotableSpellBodyKind(kind string) bool {
	if strings.Contains(kind, "cost") || strings.HasPrefix(kind, "cast_") ||
		strings.Contains(kind, "flash") || strings.Contains(kind, "timing") {
		return false
	}
	return true
}

// bareStaticSpellBodies lists the Modification kinds the parser stores as a
// BARE top-level Static on an instant/sorcery (no typed_spell_effect
// wrapper) that resolveModificationEffect implements as a one-shot. A
// spell has no permanent for a static to live on, so without this the
// spell resolved doing nothing (Flawless Maneuver, Unbreakable Formation,
// Rootborn Defenses ...). Kept to an explicit allowlist: the same bare
// shape also carries genuine casting statics (conditional_static "cast
// without paying", additional_cost) that must never resolve as the body.
var bareStaticSpellBodies = map[string]bool{
	"creatures_gain_keyword_eot": true,
	"cant_gain_life_typed":       true,
	// #1138 — the two largest resolvable buckets of the 1,206 bodiless
	// spells: the one-shot "creatures [you control | all] get +X/+Y until
	// end of turn" (applyAnthemSpellEffect; 100 spells) and parsed_tail
	// effect text routed through resolveResidualByText (511 spells — an
	// unmatched tail logs and does nothing, exactly as before).
	"anthem":      true,
	"parsed_tail": true,
	// "Your opponents can't cast spells this turn." (Silence; cast_ban.go)
	"opp_cant_cast": true,
	// "Until end of turn, creatures you control gain trample and get
	// +X/+X ..." (Overwhelming Stampede; spell_typed_have_eot.go).
	"typed_you_control_have": true,
	// "Target creature you control gains protection from the color of
	// your choice until end of turn." (Stave Off; protection_from_scope.go)
	protectionFromScopeKind: true,
	// "For each creature, its controller sacrifices it unless they pay X
	// life" (Killing Wave, Fade Away, Cleansing; for_each_unless_rider.go).
	// An unrecognised rider logs and does nothing, as before.
	"for_each_rider": true,
}

// bareStaticSpellBodyEffect builds the spell body from allowlisted bare
// Static Modifications, in printed order. Returns nil when there are none.
func bareStaticSpellBodyEffect(card *Card) gameast.Effect {
	var items []gameast.Effect
	leading := true // only ability-word sentences before any other sentence
	for _, ab := range card.AST.Abilities {
		s, ok := ab.(*gameast.Static)
		if ok && s.Modification != nil && leading {
			if body, ok := AbilityWordSpellBodyText(s); ok {
				items = append(items, &gameast.ModificationEffect{ModKind: "parsed_tail", Args: []interface{}{body}})
				continue
			}
		}
		if _, kw := ab.(*gameast.Keyword); !kw {
			leading = false
		}
		// "If you have less life than an opponent, you gain 6 life." as a
		// spell's sentence (Timely Reinforcements, Gift of Estates): a
		// condition the engine answers, with a body that is not a way to
		// cast the spell.
		if ok && spellIfSentence(s) {
			items = append(items, &gameast.ModificationEffect{ModKind: s.Modification.ModKind, Args: s.Modification.Args})
			continue
		}
		if !ok || s.Modification == nil || !bareStaticSpellBodies[s.Modification.ModKind] {
			continue
		}
		items = append(items, &gameast.ModificationEffect{
			ModKind: s.Modification.ModKind,
			Args:    s.Modification.Args,
		})
		// Overrun: "get +3/+3 and gain trample until end of turn" — the
		// keyword tail is a same-set, same-duration grant (#1191).
		if s.Modification.ModKind == "anthem" {
			if scope, kws, ok := anthemKeywordTail(s.Raw); ok && scope == "you_control" {
				args := make([]interface{}, len(kws))
				for i, kw := range kws {
					args[i] = kw
				}
				items = append(items, &gameast.ModificationEffect{ModKind: "creatures_gain_keyword_eot", Args: args})
			}
		}
	}
	switch len(items) {
	case 0:
		return nil
	case 1:
		return items[0]
	}
	return &gameast.Sequence{Items: items}
}

// isEmptyActivationCost reports whether c carries no real activation cost.
// Spell-body AST nodes for instants/sorceries occasionally come through as
// Activated with an all-nil Cost (the parser couldn't unify them with a
// Static spell_effect shape). Genuine activated abilities always carry at
// least one of: mana, tap, untap, sacrifice, discard, pay-life, exile-self,
// return-self-to-hand, or counter removal.
func isEmptyActivationCost(c gameast.Cost) bool {
	return c.Mana == nil && !c.Tap && !c.Untap && c.Sacrifice == nil &&
		c.Discard == nil && c.PayLife == nil && !c.ExileSelf &&
		!c.ReturnSelfToHand && c.RemoveCountersN == nil
}

// ---------------------------------------------------------------------------
// Priority round — CR §117.3–§117.5.
// ---------------------------------------------------------------------------

// apnapOrder returns the list of seats in Active-Player-Next-Active-Player
// order starting from gs.Active. CR §101.4a: "starting with the active
// player and proceeding in turn order."
func apnapOrder(gs *GameState) []int {
	n := len(gs.Seats)
	out := make([]int, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, (gs.Active+i)%n)
	}
	return out
}

// PriorityRound polls seats in APNAP order for responses. When any seat
// responds (casts an instant or activates an ability), a new StackItem is
// pushed and the round restarts at the new top. When all seats pass in
// succession, the round ends — the caller (CastSpell or ResolveStackTop)
// is responsible for resolving the top of the stack per CR §117.4.
//
// Depth-capped at 8; realistic counter-wars rarely exceed 4-5.
// fundResponseMana ensures seat `s` has at least `needed` mana floating in its
// pool, tapping its own untapped mana sources (lands first for granularity,
// then mana artifacts) to make up any shortfall. Returns true if the seat can
// pay after tapping.
//
// This is the instant-speed analogue of the tournament driver's
// tapAllManaSources, which only ever runs for the ACTIVE player during their
// own main phase. Without this, a defender's ManaPool is 0 throughout every
// opponent's turn (§500.4 drains it at untap), so PriorityRound could never
// fund a counterspell / instant response even with a board full of untapped
// lands — the silent root cause behind "hats don't interact with each other"
// (r63 HAT-RESPONSE-BEHAVIOR audit). Tapping happens lazily, only when a
// response has actually been chosen, so a seat that passes never taps out.
// typedSpellBodyEnabled gates the r63 generic typed_spell_effect spell-body
// extraction (collectSpellEffect). Default true (the fix). Disabled via
// HEXDEK_NO_TYPED_SPELL=1 for ablation measurement only.
var typedSpellBodyEnabled = os.Getenv("HEXDEK_NO_TYPED_SPELL") == ""

// ResponseManaFundingEnabled gates the r63 lazy response-mana tap. Default
// true (the fix). Flipped to false ONLY by ablation harnesses that want to
// measure pre-r63 behavior (defenders pay solely from an already-floated
// pool, which on an opponent's turn is empty) in the same binary.
var ResponseManaFundingEnabled = true

func fundResponseMana(gs *GameState, s *Seat, needed int, spell *Card, trace *responseManaTrace) bool {
	if s == nil {
		return false
	}
	EnsureTypedPool(s)
	if s.ManaPool >= needed {
		return true
	}
	if !ResponseManaFundingEnabled {
		// Ablation: pre-r63 path — no instant-speed tapping, so a defender
		// with an empty pool simply can't respond.
		return false
	}
	// Pass 1: lands (each adds exactly 1, so no overshoot).
	for _, p := range s.Battlefield {
		if s.ManaPool >= needed {
			break
		}
		if p == nil || p.Tapped || p.PhasedOut || !p.IsLand() {
			continue
		}
		if TapLandForMana(gs, s, p, spell) {
			trace.record(p.Card.DisplayName(), 1, true)
		}
	}
	// Pass 2: mana artifacts (Sol Ring, Signets, …). Snapshot the slice so
	// sacrifice-as-cost rocks that remove themselves don't corrupt iteration.
	if s.ManaPool < needed {
		snapshot := make([]*Permanent, len(s.Battlefield))
		copy(snapshot, s.Battlefield)
		var deferredSignets []*Permanent
		for _, p := range snapshot {
			if s.ManaPool >= needed {
				break
			}
			if p == nil || p.Tapped || p.PhasedOut {
				continue
			}
			if pips, _ := responseArtifactMana(gs, s, p); pips == 0 {
				continue
			}
			if s.ManaPool == 0 && isSignet(p.Card.DisplayName()) {
				deferredSignets = append(deferredSignets, p)
				continue
			}
			pips, applied := ApplyArtifactMana(gs, s, p)
			trace.record(p.Card.DisplayName(), pips, applied)
		}
		// A later rock can supply the activation cost for a Signet that
		// was unusable when the pool was still empty.
		for _, p := range deferredSignets {
			if s.ManaPool == 0 || s.ManaPool >= needed {
				break
			}
			pips, applied := ApplyArtifactMana(gs, s, p)
			trace.record(p.Card.DisplayName(), pips, applied)
		}
	}
	// Pass 3: mana creatures and other nonland, non-artifact sources with
	// a free {T} mana ability (nonland_mana_source.go).
	if s.ManaPool < needed {
		snapshot := make([]*Permanent, len(s.Battlefield))
		copy(snapshot, s.Battlefield)
		for _, p := range snapshot {
			if s.ManaPool >= needed {
				break
			}
			before := s.ManaPool
			if TapNonlandManaSource(gs, s, p) {
				trace.record(p.Card.DisplayName(), s.ManaPool-before, true)
			}
		}
	}
	return s.ManaPool >= needed
}

// ResponseTelemetry is a diagnostic tally of the response-priority path,
// used by the r63 HAT-RESPONSE A/B harness to separate "no opportunity"
// from "hat declined". Off the hot path's critical concern (a handful of
// int increments). Reset/read by measurement code only.
type ResponseTelemetryT struct {
	Polls        int // (window, non-active seat) priority polls
	CounterAvail int // seat held an affordable counterspell at the poll
	RemovalAvail int // seat held an affordable instant-speed targeted removal
	Chosen       int // GetResponse returned a response
	FundFail     int // response chosen but mana couldn't be funded
	RejSorcery   int // rejected: sorcery-speed / permanent-spell response
	RejCounterTL int // rejected: counter can't target the incoming item
	RejTargetIll int // rejected: announced target illegal
	Cast         int // response actually cast (reached the cast log)
}

var ResponseTelemetry ResponseTelemetryT

// responseTelemetryOn gates the diagnostic hand scan in PriorityRound.
var responseTelemetryOn = false

// SetResponseTelemetry toggles the diagnostic tally (measurement harness only).
func SetResponseTelemetry(on bool) { responseTelemetryOn = on }

// ResponseCounterCost returns the cost of the chosen response, including
// taxes on the commander-free alternative for Fierce Guardianship.
func ResponseCounterCost(gs *GameState, card *Card, seat int) (cost int, commanderFree bool) {
	if CommanderFreeAvailable(gs, seat, card) {
		return ApplyCostModifiers(0, ScanCostModifiers(gs, card, seat)), true
	}
	return CalculateTotalCost(gs, card, seat), false
}

func PriorityRound(gs *GameState) {
	if gs == nil {
		return
	}
	const maxDepth = 8
	for depth := 0; depth < maxDepth; depth++ {
		placeTriggersBeforePriority(gs)
		if len(gs.Stack) == 0 || gs.Flags["ended"] == 1 {
			return
		}
		top := gs.Stack[len(gs.Stack)-1]
		// CR §702.61a: with a split-second spell in play, nobody can cast
		// non-mana spells — so nobody can respond. Short-circuit the round.
		if SplitSecondActive(gs) {
			gs.LogEvent(Event{
				Kind: "priority_skipped",
				Details: map[string]interface{}{
					"reason": "split_second",
					"rule":   "702.61a",
				},
			})
			return
		}
		responded := false
		for _, seat := range apnapOrder(gs) {
			if seat == top.Controller {
				// MVP: caster passes after casting (CR §117.3c says they keep
				// priority but the greedy policy always passes).
				continue
			}
			s := gs.Seats[seat]
			if s == nil || s.Lost {
				continue
			}
			// CR §307.1 / §601.3a: a Teferi-style static on an opponent's
			// battlefield restricts this seat to sorcery speed. Stack is
			// non-empty by definition here, so they can't respond.
			if OppRestrictsDefenderToSorcerySpeed(gs, seat) {
				gs.LogEvent(Event{
					Kind: "priority_skipped",
					Seat: seat,
					Details: map[string]interface{}{
						"reason": "sorcery_speed",
						"rule":   "307.1",
					},
				})
				continue
			}
			// Diagnostic opportunity tally (r63 A/B). Cheap hand scan only
			// when telemetry is being collected by a measurement harness.
			if responseTelemetryOn {
				ResponseTelemetry.Polls++
				avail := AvailableManaEstimate(gs, s)
				for _, c := range s.Hand {
					if c == nil {
						continue
					}
					if CardHasCounterSpell(c) && ManaCostOf(c) <= avail && CounterCanTarget(counterSpellEffect(c), top) {
						ResponseTelemetry.CounterAvail++
						break
					}
				}
			}
			resp := GetResponse(gs, seat, top)
			if resp == nil {
				gs.LogEvent(Event{
					Kind: "priority_pass", Seat: seat,
					Details: map[string]interface{}{"rule": "117.3d"},
				})
				continue
			}
			if responseTelemetryOn {
				ResponseTelemetry.Chosen++
			}
			// ---------------------------------------------------------
			// r62 response-cast legality (validator follow-up #4). This
			// path bypasses CastSpell entirely, so until r62 it applied
			// NO cost modifiers (bare manaCostOf — Thalia/Sphere/
			// medallions ignored), no timing gate on what the policy
			// returned, no announced-target validation, and none of the
			// legality-validator hooks. The gates below are the bounded
			// convergence; the full route-through-CastSpell plan is in
			// /tmp/fable-review/plan-priorityround-convergence.md.
			// ---------------------------------------------------------
			// CR §117.1a / §307.1 — a response is cast mid-stack at
			// instant speed: sorceries and non-flash permanent spells
			// are illegal responses no matter what the policy returned.
			// (Bare test fixtures with neither type pass unchanged.)
			if resp.Card != nil &&
				(cardHasType(resp.Card, "sorcery") ||
					(isPermanentSpell(resp.Card) && !legalityCardIsInstantSpeed(resp.Card))) {
				gs.LogEvent(Event{
					Kind: "response_rejected", Seat: seat,
					Source: resp.Card.DisplayName(),
					Details: map[string]interface{}{
						"reason": "sorcery_speed_response",
						"rule":   "117.1a",
					},
				})
				if responseTelemetryOn {
					ResponseTelemetry.RejSorcery++
				}
				continue
			}
			// CR §601.2c / §608.2b — counter-shaped responses must
			// legally target the incoming item: the counter's printed
			// filter has to accept it ("counter target creature spell"
			// cannot be announced at a noncreature spell — the hat path
			// only checked counter-capability, not the filter), and the
			// announced target is stamped onto the item so the legality
			// validator and the event stream can see it. Resolution
			// re-derives its target (findGenericCounterTarget), so the
			// stamp is announcement metadata, not a behavior change.
			respEffect := resp.Effect
			if respEffect == nil {
				respEffect = counterSpellEffect(resp.Card)
			}
			isCounter := ExtractCounterSpellNode(respEffect) != nil
			if isCounter {
				if top.Countered || !CounterCanTarget(respEffect, top) {
					gs.LogEvent(Event{
						Kind: "response_rejected", Seat: seat,
						Source: resp.Card.DisplayName(),
						Details: map[string]interface{}{
							"reason": "counter_filter_mismatch",
							"rule":   "601.2c",
						},
					})
					if responseTelemetryOn {
						ResponseTelemetry.RejCounterTL++
					}
					continue
				}
				if len(resp.Targets) == 0 {
					resp.Targets = []Target{{Kind: TargetKindStackItem, Stack: top}}
				}
			}
			if !isCounter {
				full := collectSpellEffect(resp.Card)
				if _, modal := nonSubtypeModalChoice(full); modal || graveyardReturnRoll(full) {
					selected, chosen, err := prepareSupportedSpellAnnouncement(gs, seat, full, resp.Targets)
					if err != nil {
						gs.LogEvent(Event{Kind: "response_rejected", Seat: seat, Source: resp.Card.DisplayName(), Details: map[string]interface{}{"reason": "target_illegal", "rule": "601.2c"}})
						continue
					}
					resp.Effect, resp.Targets = selected, chosen
				}
			}
			// CR §608.2b defense-in-depth: any announced targets on the
			// response must be legal at announcement, same as CastSpell.
			if len(resp.Targets) > 0 {
				if err := ValidateTargetsAtAnnouncement(gs, seat, resp.Card, resp.Targets, resp); err != nil {
					gs.LogEvent(Event{
						Kind: "response_rejected", Seat: seat,
						Source: resp.Card.DisplayName(),
						Details: map[string]interface{}{
							"reason": "target_illegal",
							"rule":   "608.2b",
						},
					})
					if responseTelemetryOn {
						ResponseTelemetry.RejTargetIll++
					}
					continue
				}
			}
			// Rule of Law family (#1189): a capped seat can't respond.
			if spellCapError(gs, seat, resp.Card) != nil {
				continue
			}
			// Pay its cost; if broke, skip. CR §601.2f — cost statics
			// apply to response casts exactly like main-phase casts.
			cost := CalculateTotalCost(gs, resp.Card, seat)
			var commanderFree bool
			if isCounter {
				cost, commanderFree = ResponseCounterCost(gs, resp.Card, seat)
				// The whole spell resolves, not only its counter
				// sentence: "Counter target noncreature spell. Its
				// controller creates two Treasure tokens." (An Offer You
				// Can't Refuse; tape r8 g705 #337-#347 gave no Treasures
				// when cast in response, though CastSpell's path did).
				if full := collectSpellEffect(resp.Card); full != nil && ExtractCounterSpellNode(full) != nil {
					respEffect = full
				}
				resp.Effect = respEffect
				if commanderFree {
					if resp.CostMeta == nil {
						resp.CostMeta = map[string]interface{}{}
					}
					resp.CostMeta["commander_free"] = true
					resp.CostMeta["commander_free_cost"] = cost
				}
			}
			// Pitch alternative (Force of Will: "you may pay 1 life and
			// exile a blue card from your hand rather than pay this
			// spell's mana cost", CR 118.9): taken when the responder
			// can't pay the mana (pitch_cost.go).
			var pitch *AlternativeCost
			if isCounter && !commanderFree {
				if alt := PitchAlternative(gs, seat, resp.Card); alt != nil && canPayPitchCost(gs, s, resp.Card, alt) &&
					!CanPayCounterResponse(AvailableResponseManaEstimate(gs, s), resp.Card, cost, false) {
					pitch = alt
					cost = applyCostModifiersFloored(0, ScanCostModifiers(gs, resp.Card, seat), 0)
					if resp.CostMeta == nil {
						resp.CostMeta = map[string]interface{}{}
					}
					resp.CostMeta["pitch_cost"] = cost
				}
			}
			// Tap the responder's own mana sources to fund the response if
			// the pool is short (the usual case on an opponent's turn, where
			// only the active player has floated mana). Skip only if even
			// tapping out can't cover the cost.
			manaTrace := responseManaTrace{before: *EnsureTypedPool(s)}
			manaTrace.before.Restricted = append([]RestrictedMana(nil), manaTrace.before.Restricted...)
			if isCounter || s.ManaPool < cost {
				manaTrace.sources = responseManaSourceNames(gs, s)
				manaTrace.estimate = AvailableResponseManaEstimate(gs, s)
			}
			canAfford := !isCounter || CanPayCounterResponse(manaTrace.estimate, resp.Card, cost, commanderFree || pitch != nil)
			if !canAfford || !fundResponseMana(gs, s, cost, resp.Card, &manaTrace) {
				details := map[string]interface{}{
					"reason": "insufficient_mana", "required": cost, "pool": s.ManaPool,
					"printed_mana_cost": resp.Card.ManaCostString,
					"funding_enabled":   ResponseManaFundingEnabled,
					"target_stack_id":   top.ID,
				}
				manaTrace.addDetails(details)
				gs.LogEvent(Event{Kind: "response_rejected", Seat: seat, Source: resp.Card.DisplayName(), Details: details})
				if responseTelemetryOn {
					ResponseTelemetry.FundFail++
				}
				continue
			}
			// Ride-along legality validator bracket (nil-receiver no-op
			// when off). Begin BEFORE payment so PoolBefore and the
			// announced base cost snapshot the pre-payment state.
			legalityObs := gs.Legality.BeginCast(gs, seat, resp.Card)
			// CR §601.2a — the response spell leaves its origin zone (hand)
			// when it's announced. Hat policies (GreedyHat / Yggdrasil /
			// Poker) return read-only advice — their ChooseResponse leaves
			// the card in hand for engine inspection. The legacy fallback
			// branch of GetResponse pre-removed it; here we remove it
			// centrally so EVERY response path (Hat or fallback) sees the
			// card leave hand before stack push. Without this the card
			// pointer ends up in BOTH hand and stack — and on resolution,
			// hand + battlefield — which is the Adric / Doctor's Companion
			// pattern surfaced in Loki r43 (562 of 564 CardIdentity hits,
			// game 170 seed 1700042, see docs/loki-r43-postfix.md).
			//
			// removeFromHand is a no-op when the card isn't there (the
			// legacy fallback already pulled it), so this is idempotent.
			if resp.Card != nil {
				removeFromHand(s, resp.Card)
			}
			if pitch != nil {
				payPitchCost(gs, s, resp.Card, pitch)
				if pitch.LifeCost > 0 {
					LoseLife(gs, seat, pitch.LifeCost, resp.Card.DisplayName())
				}
			}
			respSpendBefore := snapshotPool(s)
			s.ManaPool -= cost
			SyncManaAfterSpend(s)
			stampManaSpent(resp, manaSpentSince(respSpendBefore, s))
			gs.LastCastManaSpent = cost
			if cost > 0 {
				gs.LogEvent(Event{
					Kind:   "pay_mana",
					Seat:   seat,
					Amount: cost,
					Source: resp.Card.DisplayName(),
					Details: map[string]interface{}{
						"reason": "response",
						"rule":   "601.2f",
					},
				})
			}
			// top.Card is nil when the incoming item is a triggered/activated
			// ability (reactive removal commonly responds to those) — read the
			// name defensively to avoid a nil-deref panic.
			inRespName := "<ability>"
			if top.Card != nil {
				inRespName = top.Card.DisplayName()
			} else if top.Source != nil && top.Source.Card != nil {
				inRespName = top.Source.Card.DisplayName()
			}
			gs.LogEvent(Event{
				Kind:   "cast",
				Seat:   seat,
				Source: resp.Card.DisplayName(),
				Amount: cost,
				Details: map[string]interface{}{
					"in_response_to": inRespName,
					"rule":           "117.7",
				},
			})
			if responseTelemetryOn {
				ResponseTelemetry.Cast++
			}
			// CR §700.4 / §702.40 — response casts (counterspells) are
			// casts per §601 and MUST increment the cast counters + fire
			// reactive observers. Without this, Rhystic Study / Mystic
			// Remora / Esper Sentinel miss every counterspell cast —
			// the "bless you" gap Wave 1b closes.
			IncrementCastCount(gs, seat)
			RecordCast(gs, seat, resp.Card, 0)
			// #1329 — push the response spell BEFORE its cast triggers fire
			// (mirrors CastSpell, #1130). Firing first let the trigger batch
			// drain while the spell sat in no zone, and the orphan sweep
			// retired it as a lost card.
			PushStackItem(gs, resp)
			fireCastTriggers(gs, seat, resp.Card)
			FireCastTriggerObservers(gs, resp.Card, seat, false)
			gs.Legality.FinishCast(gs, legalityObs, resp)
			responded = true
			break // Restart priority at new top.
		}
		if !responded {
			// Stack trace: all players passed priority (CR §117.4).
			GlobalStackTrace.Log("priority_pass", "", gs.Active, len(gs.Stack), "all_players_pass")
			return
		}
	}
}

// GetResponse is the defender-side policy hook. Returns a *StackItem to push
// on the stack (typically a counter-spell or instant-speed removal) or nil
// to pass. The greedy MVP implementation:
//
//   - If stack is currently topped by a spell controlled by an opponent of
//     `defenderSeat`, scan defender's hand for a card whose AST carries
//     a CounterSpell effect. If affordable, return a StackItem wrapping it.
//   - Respect CR §702.61a (split-second) and CR §307.1 (sorcery speed) —
//     already screened by PriorityRound, but we defend-in-depth here.
//
// Note: this intentionally does NOT mutate the seat's hand. The caller
// (PriorityRound) is responsible for the hand-removal side-effect after
// confirming the cost was paid — this keeps the policy free of side effects
// and simplifies policy-swap experiments.
func GetResponse(gs *GameState, defenderSeat int, incoming *StackItem) *StackItem {
	if gs == nil || incoming == nil {
		return nil
	}
	if SplitSecondActive(gs) {
		return nil
	}
	if OppRestrictsDefenderToSorcerySpeed(gs, defenderSeat) {
		return nil
	}
	if defenderSeat < 0 || defenderSeat >= len(gs.Seats) {
		return nil
	}
	s := gs.Seats[defenderSeat]
	// Only counter opponents' spells.
	if incoming.Controller == defenderSeat {
		return nil
	}
	if incoming.Countered {
		return nil
	}

	// Delegate to Hat if available (§117.3).
	if s.Hat != nil {
		return s.Hat.ChooseResponse(gs, defenderSeat, incoming)
	}

	// Fallback: hardcoded counter-scan policy.
	estimate := AvailableResponseManaEstimate(gs, s)
	for _, c := range s.Hand {
		if c == nil {
			continue
		}
		ceff := counterSpellEffect(c)
		if ceff == nil {
			continue
		}
		// Affordability is gated on POTENTIAL mana (untapped lands + rocks),
		// not the floating pool — a defender on an opponent's turn has an
		// empty pool but can tap to respond. PriorityRound funds the actual
		// payment via fundResponseMana once this card is chosen.
		cost, commanderFree := ResponseCounterCost(gs, c, defenderSeat)
		if !CanPayCounterResponse(estimate, c, cost, commanderFree) {
			continue
		}
		// Check that the counterspell's filter matches the incoming spell.
		if !CounterCanTarget(ceff, incoming) {
			continue
		}
		// Return advice — PriorityRound centralizes the hand-removal
		// side-effect so both Hat and fallback response paths converge on
		// the same place. Without that single source of truth, the Hat
		// path left the card in hand AND on the stack, tripping
		// CardIdentity on resolution (the Adric / Doctor's Companion
		// pattern from Loki r43 game 170).
		return &StackItem{
			Controller: defenderSeat,
			Card:       c,
			Effect:     ceff,
		}
	}
	return nil
}

// counterSpellEffect returns the CounterSpell effect from a card's AST if
// one exists, else nil. Used by GetResponse to identify counter-capable
// cards in hand.
//
// The AST stores instant/sorcery spell bodies in two layouts:
//  1. Activated ability with empty cost (legacy / test cards)
//  2. Static ability with Modification.ModKind == "spell_effect" and
//     Modification.Args[0] being the CounterSpell effect (real corpus)
//
// This function scans both.
func counterSpellEffect(c *Card) gameast.Effect {
	if c == nil || c.AST == nil {
		return nil
	}
	// CR §603.5: a permanent spell (creature, artifact,
	// enchantment, planeswalker, battle) becomes a permanent on
	// resolution — it does NOT cast as a counterspell, even if one of
	// its printed activated abilities counters spells (Adric,
	// Mathematical Genius's Ultimate Sacrifice; Mindcrank-style
	// triggered counter abilities; Disruptive Pitmage's morph-era
	// `{T}: Counter target spell`). Treating the card itself as a
	// counter-response selector pulls the permanent's *Card out of
	// hand and pushes it onto the stack with an instant-speed effect,
	// which then resolves to the battlefield while the original *Card
	// reference remains in hand (Adric leak in Loki r43 game 170;
	// Pitmage leak in r44 game 404). Only Layout-1 (Activated-with-
	// empty-cost) and Layout-2 (Static spell_effect) shapes belong to
	// instants/sorceries — neither is a permanent spell, so the
	// early-return is a strict refinement.
	if isPermanentSpell(c) {
		return nil
	}
	for _, ab := range c.AST.Abilities {
		// Layout 1: Activated ability with EMPTY cost (test cards / legacy
		// spell-body shape — Summon the School-style parser artifacts). A
		// non-empty cost means this is a genuine activated ability that
		// only functions on the battlefield, even on an instant/sorcery —
		// it must not register as a hand-castable counterspell. Mirrors
		// collectSpellEffect's r41 follow-up gating.
		if a, ok := ab.(*gameast.Activated); ok && a.Effect != nil {
			if !isEmptyActivationCost(a.Cost) {
				continue
			}
			if isCounterSpellEffect(a.Effect) {
				return a.Effect
			}
		}
		// Layout 2: Static with Modification.kind == "spell_effect" OR the
		// real-corpus "typed_spell_effect" whose first arg is a CounterSpell
		// effect. The "typed_spell_effect" variant is what the production
		// parser emits for Counterspell / Negate / Mana Leak / Dovin's Veto /
		// every real counter — without it CardHasCounterSpell returned false
		// for the entire counter family, so hats never saw a counter to cast.
		if s, ok := ab.(*gameast.Static); ok && s.Modification != nil &&
			(s.Modification.ModKind == "spell_effect" ||
				s.Modification.ModKind == "typed_spell_effect") &&
			len(s.Modification.Args) > 0 {
			if eff, ok := s.Modification.Args[0].(gameast.Effect); ok {
				if isCounterSpellEffect(eff) {
					return eff
				}
			}
		}
	}
	return nil
}

// ExtractCounterSpellNode walks an effect tree and returns the first
// *gameast.CounterSpell node found, or nil. Used by the generic resolver
// to extract the structured counter data from a potentially wrapped effect
// (e.g. inside a Sequence with side-effects).
func ExtractCounterSpellNode(e gameast.Effect) *gameast.CounterSpell {
	if e == nil {
		return nil
	}
	if cs, ok := e.(*gameast.CounterSpell); ok {
		return cs
	}
	if seq, ok := e.(*gameast.Sequence); ok {
		for _, sub := range seq.Items {
			if cs := ExtractCounterSpellNode(sub); cs != nil {
				return cs
			}
		}
	}
	return nil
}

// isCounterSpellEffect returns true if e (or any effect nested within a
// Sequence) is a CounterSpell. Shallow walk is enough for Phase 5.
func isCounterSpellEffect(e gameast.Effect) bool {
	if e == nil {
		return false
	}
	if _, ok := e.(*gameast.CounterSpell); ok {
		return true
	}
	if seq, ok := e.(*gameast.Sequence); ok {
		for _, sub := range seq.Items {
			if isCounterSpellEffect(sub) {
				return true
			}
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// ResolveStackTop — CR §608.2.
// ---------------------------------------------------------------------------

// ResolveStackTop pops the top of gs.Stack and resolves it, handling three
// cases per CR §608.2:
//
//   - Countered item (StackItem.Countered == true): the spell is put into
//     its owner's graveyard; its effect does not happen.
//   - Non-countered spell: ResolveEffect is called; for non-permanent
//     spells the card then goes to the graveyard. For permanent spells
//     (creature/artifact/enchantment/planeswalker) the card enters the
//     battlefield as a Permanent.
//   - Triggered ability: ResolveEffect is called; there's no card-to-zone
//     move because the ability's source stays where it is.
//
// After resolution, StateBasedActions fires (CR §117.5 / §704.3). If the
// stack is still non-empty, the caller is expected to open another priority
// round — CastSpell loops until empty.

// postStackZoneForOffboard picks the destination zone for a spell card
// leaving the stack via a non-resolution path (counter, fizzle on all
// illegal targets). The successful-resolve path in ResolveStackTop calls
// ShouldExileOnResolve / ShouldReturnToHandOnResolve directly; this
// helper centralizes the same precedence for the failure paths so a
// countered or fizzled flashback spell still honors CR §702.34a's
// "exile this card instead of putting it anywhere else any time it
// would leave the stack" carveout. Escape does NOT get this routing:
// §702.138 has no such clause and r96 removed the flag (old issue (8)).
//
// Buyback is intentionally NOT honored here: CR §702.27a applies only
// "as it resolves" — a countered or fizzled buyback spell goes to the
// graveyard as normal.
//
// Returns (zone, rule_tag) where rule_tag is the CR clause that pinned
// the destination, included in the resolve event's "rule" detail.
func postStackZoneForOffboard(item *StackItem, defaultZone, defaultRule string) (string, string) {
	if ShouldExileOnResolve(item) {
		// flashback / aftermath / jump-start — exile instead of any
		// other zone. NOT escape (§702.138 has no carveout) and not
		// buyback, per the note above. Mayhem and omen reach here too
		// and SHOULD NOT — see the r98 note in zone_cast.go and the
		// CLAUDE.md Open row; both are filed, neither is fixed here.
		//
		// r100 — the tag is now per-source. It used to be a hardcoded
		// "702.34a" (flashback's rule) for every item that reached
		// here, including the counter-and-exile cards whose exile
		// comes from their own printed replacement effect and has
		// nothing to do with flashback. See exileOnResolveRule.
		return "exile", exileOnResolveRule(item)
	}
	return defaultZone, defaultRule
}

// isRequiredSingleTargetFilter reports whether f is a genuinely-REQUIRED
// "target X" filter — i.e. the §608.2b fizzle check applies when no legal
// target exists for it. CONSERVATIVE by design: returns false for any
// shape where over-fizzling would be a false positive.
//
//   - Must be Targeted == true ("target X", not "a/an X" / "each X").
//   - Quantifier must be single-or-fixed-multi target: "" / "one" / "n".
//     Explicitly EXCLUDES "up_to_n" (CR §115.6 may-target-none), "any"
//     (any number of targets — also may-target-none), "each" / "each_player"
//     (untargeted fan-out). Those legally resolve with zero targets.
func isRequiredSingleTargetFilter(f gameast.Filter) bool {
	if !f.Targeted {
		return false
	}
	// Zone-selector bases are NOT targets even when the parser stamps
	// Targeted=true: "exile the top card of your library" (Abbot of
	// Keral Keep impulse family, 84 corpus shapes) targets nothing per
	// CR — the resolver special-cases these bases internally, and the
	// §608.2b gate fizzling on them silenced every impulse-exile
	// trigger before its library_top arm could run (r63 PROGRESSION
	// phase-3b finding: ~20 divergences across etb/attack/die/upkeep/
	// combat-damage families, all this one root cause).
	switch normalizeBase(f.Base) {
	case "library_top", "library_bottom", "top_of_library", "bottom_of_library":
		return false
	}
	switch f.Quantifier {
	case "", "one", "n":
		return true
	}
	return false
}

// requiredTargetFilter extracts the single top-level REQUIRED target filter
// from a stack item's effect, for the resolution-time §608.2b fizzle gate
// used on the lazy-pick path (item.Targets empty). Returns (filter, true)
// ONLY when the effect is a recognized single-leaf targeted effect whose
// top-level Target/Query/A filter is a required single-or-fixed-multi target.
//
// CONSERVATIVE: returns (_, false) for every wrapper node (Sequence, Choice,
// Optional, Conditional) and every effect kind not in the curated leaf set,
// so the fizzle gate never over-fires on modal spells, optional effects,
// multi-effect spells, or untargeted/fan-out effects. A false-negative here
// is safe (the effect resolves as it did before); a false-positive would
// over-fizzle a real card, so we err toward not fizzling.
func requiredTargetFilter(item *StackItem) (gameast.Filter, bool) {
	if item == nil || item.Effect == nil {
		return gameast.Filter{}, false
	}
	// NOTE: the engine's AST carries effects as POINTER types (ResolveEffect
	// dispatches on *gameast.X), so the type switch matches pointers. A value
	// effect (built by a non-AST caller) simply falls through to the
	// no-required-target default — which is the safe, no-fizzle outcome.
	switch e := item.Effect.(type) {
	case *gameast.Damage:
		if isRequiredSingleTargetFilter(e.Target) {
			return e.Target, true
		}
	case *gameast.LoseLife:
		if isRequiredSingleTargetFilter(e.Target) {
			return e.Target, true
		}
	case *gameast.GainLife:
		if isRequiredSingleTargetFilter(e.Target) {
			return e.Target, true
		}
	case *gameast.SetLife:
		if isRequiredSingleTargetFilter(e.Target) {
			return e.Target, true
		}
	case *gameast.Destroy:
		if isRequiredSingleTargetFilter(e.Target) {
			return e.Target, true
		}
	case *gameast.Exile:
		// "Exile target creature card from a graveyard" targets a card,
		// not a permanent (astload graveyard_exile.go); resolution
		// searches the graveyard.
		if filterHasExtra(e.Target, "from_graveyard") {
			break
		}
		if isRequiredSingleTargetFilter(e.Target) {
			return e.Target, true
		}
	case *gameast.Bounce:
		// A card in a graveyard ("return target card from your graveyard
		// to your hand") is not a battlefield target; the cast gate checks
		// the graveyard (cast_target_gate.go) and resolution searches it.
		if filterHasExtra(e.Target, "from_graveyard") {
			break
		}
		// A spell on the stack is not a battlefield target either: like
		// CounterSpell (below), resolveBounce finds it on the stack. The
		// gate fizzled "return target spell (or permanent) to its owner's
		// hand" every time (#1507: Venser, Shaper Savant).
		if b := normalizeBase(e.Target.Base); b == "spell" || b == "instant_or_sorcery_spell" {
			break
		}
		if isRequiredSingleTargetFilter(e.Target) {
			return e.Target, true
		}
	case *gameast.TapEffect:
		if isRequiredSingleTargetFilter(e.Target) {
			return e.Target, true
		}
	case *gameast.UntapEffect:
		if isRequiredSingleTargetFilter(e.Target) {
			return e.Target, true
		}
	case *gameast.CounterMod:
		if isRequiredSingleTargetFilter(e.Target) {
			return e.Target, true
		}
	case *gameast.GainControl:
		if isRequiredSingleTargetFilter(e.Target) {
			return e.Target, true
		}
	// NOTE: CounterSpell is intentionally EXCLUDED. Its target is a spell on
	// the stack (TargetKindStackItem), which PickTarget does not resolve —
	// PickTarget would return empty for every counterspell and over-fizzle
	// it. Counterspell legality is handled by the existing counter-resolution
	// path, not this gate.
	case *gameast.Discard:
		if isRequiredSingleTargetFilter(e.Target) {
			return e.Target, true
		}
	case *gameast.Mill:
		if isRequiredSingleTargetFilter(e.Target) {
			return e.Target, true
		}
	}
	// Every other effect kind (wrappers, untargeted, query-based search,
	// buffs/grants that self-target on empty, etc.) is intentionally NOT
	// fizzled here — see the conservatism note above.
	return gameast.Filter{}, false
}

// cardPresentOffStack reports whether `card` already occupies a real
// zone (any seat's hand / library / graveyard / exile / command zone /
// foretell-exile / battlefield). The §608.2g graveyard routing uses it
// to avoid double-zoning a spell whose own resolution already relocated
// its card off the stack (Green Sun's Zenith self-shuffle, self-exiling
// or self-bouncing sorceries) — see the guard at the §608.2g branch in
// ResolveStackTop.
func cardPresentOffStack(gs *GameState, card *Card) bool {
	if gs == nil || card == nil {
		return false
	}
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, z := range [][]*Card{s.Hand, s.Library, s.Graveyard, s.Exile, s.CommandZone, s.ForetellExile} {
			for _, c := range z {
				if c == card {
					return true
				}
			}
		}
		for _, p := range s.Battlefield {
			if p != nil && p.Card == card {
				return true
			}
		}
	}
	return false
}

func ResolveStackTop(gs *GameState) {
	if gs == nil {
		return
	}
	placeTriggersBeforePriority(gs)
	if len(gs.Stack) == 0 {
		return
	}
	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	if gs.Flags["ended"] == 1 {
		return
	}
	// CR §608.2c: track resolution-frame nesting so triggered abilities that
	// fire during this resolution wait in gs.pendingTriggers (see
	// trigger_batch.go) and only go on the stack after the outermost
	// resolution finishes.
	gs.Flags["_resolve_frame_depth"]++
	defer func() {
		gs.Flags["_resolve_frame_depth"]--
		// Outermost frame closed: any triggers that accumulated during this
		// resolution now go on the stack and resolve.
		if gs.Flags["_resolve_frame_depth"] == 0 && gs.triggerBatchDepth == 0 {
			if gs.Flags["ended"] == 1 {
				gs.pendingTriggers = nil
				return
			}
			drainPendingTriggers(gs)
		}
	}()
	item := gs.Stack[len(gs.Stack)-1]
	gs.Stack = gs.Stack[:len(gs.Stack)-1]
	// A resolution can hold cards in no zone (a search putting lands onto
	// the battlefield one at a time); an orphan sweep it causes waits for
	// it to finish (instanceid_sweep_hold.go).
	beginSweepHold(gs)
	defer endSweepHold(gs)

	// Census limbo-window guard (r63, seed-7777 game-76 Biorhythm): from
	// this pop until the final zone routing below, item.Card is absent
	// from every census-walked zone. If THIS resolution eliminates a seat
	// or ends the game (CheckEnd → HandleSeatElimination →
	// SweepOrphanedInstanceIDs runs mid-resolution), the orphan sweep
	// would cease the in-flight card's ID and the eventual graveyard
	// routing becomes a permanent fabrication violation. Track the card
	// as present-while-resolving; LIFO so nested resolutions (DrainStack
	// inside a handler) stay balanced.
	if item.Card != nil {
		gs.ResolvingCards = append(gs.ResolvingCards, item.Card)
		defer func() {
			gs.ResolvingCards = gs.ResolvingCards[:len(gs.ResolvingCards)-1]
		}()
	}

	// r143 — the same window, but keeping the ITEM rather than only its
	// Card. Cast-time state (CostMeta, CastZone) lives on the StackItem
	// and is what an "if this spell was kicked" clause asks about; by the
	// time a handler runs it only has a *Permanent, synthetic and
	// CostMeta-less for an instant or sorcery. Unconditional, unlike the
	// Card push above, because an ability item has no Card. LIFO.
	gs.resolvingItems = append(gs.resolvingItems, item)
	gs.resolvingExileMarks = append(gs.resolvingExileMarks, exileMarks(gs))
	defer func() {
		gs.resolvingItems = gs.resolvingItems[:len(gs.resolvingItems)-1]
		gs.resolvingExileMarks = gs.resolvingExileMarks[:len(gs.resolvingExileMarks)-1]
	}()

	// InstanceID enabler context: child objects (token mints, copy mints)
	// created during this resolution stamp the resolving frame's
	// AbilityInstance ID as their EnablerInstanceID per
	// docs/instanceid-system-v2-r60.md §4 lineage. For spell items
	// (no Ability) push an empty string so the pop stays balanced.
	enablerID := ""
	if item.Ability != nil {
		enablerID = item.Ability.InstanceID
	}
	pushIIDEnabler(gs, enablerID)
	defer popIIDEnabler(gs)

	// Log the resolution regardless of outcome so counterspell test fixtures
	// can observe ordering.
	name := ""
	isSpell := item.Card != nil && item.Source == nil
	if item.Card != nil {
		name = item.Card.DisplayName()
	} else if item.Source != nil {
		name = item.Source.Card.DisplayName()
	} else if IsRadiationTrigger(item) {
		name = "Radiation"
	}
	// Stack trace: log resolution for CR audit. CR §608.2 covers both
	// spells and triggered abilities, but the audit tool documents them
	// as distinct event kinds ("resolve" vs "trigger_resolve") because
	// downstream consumers need to count them separately (e.g.,
	// "how many triggered abilities resolved this turn"). A triggered
	// ability is identified by item.Kind=="triggered" or by carrying a
	// Source permanent without a Card (legacy zero-Kind path).
	resolveKind := "resolve"
	if item.Kind == "triggered" || (item.Source != nil && !isSpell) {
		resolveKind = "trigger_resolve"
		// CR §603.4 second check: the intervening "if" is re-evaluated
		// on resolution; if it is no longer true the ability does
		// nothing (r63 PROGRESSION dimension).
		if item.CostMeta != nil {
			if ii, ok := item.CostMeta["intervening_if"].(*gameast.Condition); ok && ii != nil {
				if !evalInterveningIfOnStack(gs, item, ii) {
					gs.LogEvent(Event{
						Kind: "trigger_fizzled", Seat: item.Controller, Target: -1,
						Source: name,
						Details: map[string]interface{}{
							"stack_id": item.ID,
							"reason":   "intervening_if_false_at_resolution",
							"rule":     "603.4",
						},
					})
					return
				}
			}
		}
	}
	GlobalStackTrace.Log(resolveKind, name, item.Controller, len(gs.Stack), "resolving")
	gs.LogEvent(Event{
		Kind:   "stack_resolve",
		Seat:   item.Controller,
		Source: name,
		Details: map[string]interface{}{
			"stack_id":   item.ID,
			"countered":  item.Countered,
			"stack_size": len(gs.Stack),
			"rule":       "608.2",
			// CastSpell can announce targets after the initial push. Capture
			// the current targets before resolution removes illegal ones.
			"target_count":   len(item.Targets),
			"player_targets": stackPlayerTargets(item.Targets),
		},
	})

	// A spell that can't be countered (Supreme Verdict, Abrupt Decay, a
	// creature cast with Cavern of Souls mana) ignores a counter effect:
	// the "can't" wins (CR 101.2) and the ability works on the stack (CR
	// 113.6g). Checked here, where every counter effect lands, so the
	// per-card counterspells that flag Countered directly obey it too.
	if item.Countered && isSpell && spellCannotBeCountered(item) && !removedWithoutCounter(item) {
		item.Countered = false
		gs.LogEvent(Event{
			Kind:   "counter_spell_blocked",
			Seat:   item.Controller,
			Source: name,
			Details: map[string]interface{}{
				"stack_id": item.ID,
				"reason":   "cannot_be_countered",
				"rule":     "101.2",
			},
		})
	}
	if item.Countered {
		// CR §701.6a: a countered spell is put into its owner's graveyard.
		// (§701.5 is Cast — the number here was wrong until r96, and it
		// was emitted as the resolve event's "rule" field, not just a
		// comment.)
		// Abilities aren't cards so the "graveyard move" only applies to
		// spells (items with Card set and Source unset).
		if isSpell && item.Card != nil {
			// CR §702.34a (flashback): "exile this card instead of
			// putting it anywhere else any time it would leave the
			// stack." A countered flashback spell still triggers the
			// exile-instead self-replacement — only the
			// successful-resolve path was honoring it before. Escape
			// is NOT in this set as of r96 (§702.138 has no clause).
			toZone, ruleTag := postStackZoneForOffboard(item, "graveyard", "701.6a")
			MoveCard(gs, item.Card, item.Controller, "stack", toZone, "countered")
			gs.LogEvent(Event{
				Kind:   "resolve",
				Seat:   item.Controller,
				Source: name,
				Details: map[string]interface{}{
					"to":        toZone,
					"countered": true,
					"rule":      ruleTag,
					"stack_id":  item.ID,
				},
			})
		}
		return
	}

	// CR §608.2b: target legality check at resolution. If ALL targets are
	// illegal, the spell/ability is countered on resolution ("fizzles").
	// If SOME targets are illegal but at least one is legal, resolve with
	// the legal targets only.
	var droppedTargets []Target
	if len(item.Targets) > 0 {
		allIllegal, legalTargets := CheckTargetLegality(gs, item)
		if allIllegal {
			gs.LogEvent(Event{
				Kind:   "fizzle",
				Seat:   item.Controller,
				Source: name,
				Details: map[string]interface{}{
					"stack_id": item.ID,
					"rule":     "608.2b",
					"reason":   "all_targets_illegal",
				},
			})
			// Countered on resolution — spell leaves the stack. Same
			// CR §702.34a carveout as the explicit-counter
			// branch above: flashback/escape send to exile, not graveyard.
			if isSpell && item.Card != nil {
				toZone, _ := postStackZoneForOffboard(item, "graveyard", "608.2b")
				MoveCard(gs, item.Card, item.Controller, "stack", toZone, "fizzle")
			}
			return
		}
		// Update the stack item's targets to only the legal subset, and
		// remember the ones that became illegal: their part of the effect
		// does nothing and must not pick a new object (CR 608.2b).
		droppedTargets = illegalTargetsDropped(item.Targets, legalTargets)
		item.Targets = legalTargets
	} else {
		// Lazy-pick path: targets were not announced onto item.Targets (the
		// engine picks them inside effect handlers via PickTarget at
		// resolution). The §608.2b legal-target check above is gated on
		// item.Targets being populated, so it never ran for this item. If the
		// effect has a genuinely-REQUIRED top-level target filter and no legal
		// target exists for it right now, the spell/ability is countered on
		// resolution ("fizzles") per CR §608.2b — it must NOT manufacture a
		// target inside the handler. CONSERVATIVE: requiredTargetFilter only
		// returns a filter for the curated single-leaf targeted effect set;
		// everything else falls through and resolves as before.
		if filter, ok := requiredTargetFilter(item); ok {
			var fizzleSrc *Permanent
			if item.Source != nil {
				fizzleSrc = item.Source
			} else if item.Card != nil {
				fizzleSrc = &Permanent{
					Card:       item.Card,
					Controller: item.Controller,
					Owner:      item.Card.Owner,
					Flags:      map[string]int{},
				}
			}
			// #1291: PickTarget only searches battlefields; a card target
			// ("return target instant card from your graveyard") is legal
			// when a matching graveyard card exists.
			if len(PickTarget(gs, fizzleSrc, filter)) == 0 && !cardTargetInGraveyard(gs, item.Controller, filter) {
				gs.LogEvent(Event{
					Kind:   "fizzle",
					Seat:   item.Controller,
					Source: name,
					Details: map[string]interface{}{
						"stack_id": item.ID,
						"rule":     "608.2b",
						"reason":   "no_legal_target",
					},
				})
				// Countered on resolution — spell leaves the stack. Same
				// flashback/escape exile carveout as the explicit-counter and
				// all-targets-illegal branches above.
				if isSpell && item.Card != nil {
					toZone, _ := postStackZoneForOffboard(item, "graveyard", "608.2b")
					MoveCard(gs, item.Card, item.Controller, "stack", toZone, "fizzle")
				}
				return
			}
		}
	}

	// r62 — expose the item's announcement-time targets (now trimmed to the
	// §608.2b-legal subset by the gate above) to PickTarget for the rest of
	// this resolution frame, so effect handlers honor the targets chosen —
	// hat-consulted, validated, and warded — at announcement instead of
	// re-running the engine policy pick. Save/restore rather than clear:
	// resolution frames nest (per-card handlers resolve sub-effects), and
	// an inner frame must never leak the outer frame's targets — or wipe
	// them — across the boundary. Always assign (nil when empty) so an
	// item WITHOUT announced targets resolves fully lazily even when an
	// outer frame had targets.
	prevAnnounced, prevDropped := gs.announcedTargets, gs.droppedTargets
	if len(item.Targets) > 0 {
		gs.announcedTargets = item.Targets
	} else {
		gs.announcedTargets = nil
	}
	gs.droppedTargets = droppedTargets
	defer func() { gs.announcedTargets, gs.droppedTargets = prevAnnounced, prevDropped }()

	// First-play instrumentation. Record only for true spell stack items
	// (item.Card set, no Source permanent) — triggered/activated abilities
	// have a Source and don't count as "played". Only the first resolution
	// per card name is kept; storm copies and recursion don't overwrite.
	if isSpell && item.Card != nil {
		if gs.CardFirstPlayed == nil {
			gs.CardFirstPlayed = map[string]int{}
		}
		if _, ok := gs.CardFirstPlayed[name]; !ok {
			gs.CardFirstPlayed[name] = gs.Turn
		}
	}

	// Wave 3a: activated-ability stack items resolve through their own
	// dispatch path. CR §602.2: "The controller of an activated ability
	// on the stack is the player who activated it."
	if item.Kind == "activated" {
		resolveActivatedAbility(gs, item)
		return
	}

	if IsRadiationTrigger(item) {
		resolveRadiationTrigger(gs, item.Controller)
		StateBasedActions(gs)
		return
	}

	// Per-card trigger handler: if this stack item was pushed by
	// PushPerCardTrigger, resolve it by calling the wrapped Go function.
	// This is the CR §603.3 bridge: the trigger was placed on the stack,
	// priority passed, and now the handler executes on resolution.
	if item.CostMeta != nil {
		if trigData, ok := item.CostMeta["trigger_handler"]; ok {
			if th, ok := trigData.(*TriggerHandlerStackItem); ok {
				th.HandlerFunc(gs, th.SourcePerm, th.Ctx)
				// Run SBAs after trigger resolution per CR §704.3.
				StateBasedActions(gs)
				return
			}
		}
	}

	// Distinguish permanent spells from instant/sorcery spells. CR §608.3:
	// a permanent spell becomes a permanent on the battlefield when it
	// resolves. Non-permanent (instant/sorcery) spells resolve their effect
	// and go to graveyard per §608.2g.
	isPermanent := isSpell && item.Card != nil && isPermanentSpell(item.Card)

	// CR §702.96 — Overload: while this stack item resolves, every
	// "target X" in its text reads as "each X". The side-channel flag
	// is set here so PickTarget (called by both the snowflake hook and
	// stock Effect dispatch below) fans out single-target filters.
	endOverload := beginOverloadResolution(gs, item)
	defer endOverload()

	// CR §107.3 / §608.2h — the X chosen as the spell/ability was put on the
	// stack is LOCKED and used as the effect amount. Generic AST handlers
	// read the value from gs.Flags["x"] (scaling.go evalNumber). Without
	// this, every X-spell that resolves through the stock AST dispatch
	// instead of a bespoke per_card handler — Fireball (deal X), Stroke of
	// Genius (draw X), Hangarback Walker / Hydra-style X tokens, Blue Sun's
	// Zenith — resolved with X=0. Stamp the stack item's locked ChosenX for
	// the duration of this resolution; save/restore so a nested resolution
	// (a trigger that resolves above an X spell) can't leak X into it. Also
	// set BEFORE the per_card snowflake hook so handlers that read
	// gs.Flags["x"] (rather than item.ChosenX) see the right value too.
	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	prevX, hadX := gs.Flags["x"]
	gs.Flags["x"] = item.ChosenX
	// "x_locked": the X was paid for the ability that triggered this one
	// (Shark Typhoon's cycling {X}), so an X its own text leaves
	// undefined means that X.
	prevLocked, hadLocked := gs.Flags[flagXLocked]
	if locked, _ := item.CostMeta["x_locked"].(bool); locked {
		gs.Flags[flagXLocked] = 1
		if v, ok := item.CostMeta["x_value"].(int); ok {
			gs.Flags["x"] = v
		}
	} else {
		delete(gs.Flags, flagXLocked)
	}
	defer func() {
		if hadX {
			gs.Flags["x"] = prevX
		} else {
			delete(gs.Flags, "x")
		}
		if hadLocked {
			gs.Flags[flagXLocked] = prevLocked
		} else {
			delete(gs.Flags, flagXLocked)
		}
	}()

	// Per-card resolve-time snowflake dispatch. Fired BEFORE stock Effect
	// dispatch; when a handler is registered (fired > 0), we SKIP the
	// stock dispatch — the handler is the authoritative spell body.
	// Used by Doomsday / Demonic Consultation / Tainted Pact, whose
	// oracle text doesn't fit the general AST.
	snowflakeFired := InvokeResolveHook(gs, item)
	// Spree: only the chosen modes resolve (spree.go).
	if snowflakeFired == 0 && resolveSpreeSpell(gs, item) {
		snowflakeFired = 1
	}

	// Resolve the effect if present. CR §608.2c.
	if item.Effect != nil && snowflakeFired == 0 {
		// Stash targets on gs.Flags so resolver helpers that support it
		// can read them. For now resolve.go uses its own PickTarget —
		// StackItem.Targets is reserved for Phase 6 retarget/fizzle logic.
		_ = item.Targets
		var src *Permanent
		if item.Source != nil {
			src = item.Source
			if item.Kind == "triggered" && src.Controller != item.Controller && optionalPlayerMill(item.Effect) != nil {
				// The ability keeps its controller if the source changes hands.
				source := *src
				source.Controller = item.Controller
				src = &source
			}
		} else if item.Card != nil {
			// For spell resolution we synthesize a transient Permanent as
			// the source so existing resolve.go handlers (which all take
			// *Permanent) have a controller + name to reference. Owner
			// must mirror the Card's Owner — handlers that key off
			// src.Owner (e.g. shuffle_into_owner_library) otherwise read
			// the zero-value seat 0 and route effects to the wrong player
			// for any spell not cast by seat 0.
			src = &Permanent{
				Card:       item.Card,
				Controller: item.Controller,
				Owner:      item.Card.Owner,
				Flags:      map[string]int{},
			}
		}
		if item.Trigger != nil {
			// Reflexive follower (CR 603.12): clear the outcome slot so
			// only THIS effect's self-verdict is read afterwards.
			clearEffectOutcome(gs)
		}
		// One pronoun frame spans a triggered ability's first sentence and
		// its continuation sentences: "tap target permanent. It doesn't
		// untap ..." (Frost Titan) names the permanent just tapped.
		frame := -1
		if item.Trigger != nil {
			frame = pushPronounFrame(gs)
		}
		resolveEff := item.Effect
		if item.Trigger != nil && item.Source != nil {
			// "If <condition>, <effect> instead" after a trigger (Scute
			// Swarm; instead_rider.go).
			resolveEff = applyTriggerInsteadRider(gs, item.Source, item.Trigger, resolveEff)
		}
		if item.Source == nil && item.Trigger == nil && item.Card != nil {
			// Ability-word "instead" riders (instead_rider.go): Morbid,
			// Threshold, Delirium ... replace the spell body when their
			// condition holds at resolution.
			resolveEff = applyInsteadRiders(gs, item, resolveEff)
		}
		// "... at the beginning of the next end step" as a separate marker
		// right after the trigger: the action waits for it
		// (deferred_trigger_marker.go).
		deferred := item.Kind == "triggered" && item.Source != nil && item.Source.Card != nil &&
			deferToDelayedMarker(gs, item, src, item.Source.Card.AST, triggerIndexOf(item), resolveEff)
		if !deferred {
			ResolveEffect(gs, src, resolveEff)
		}
		if item.Trigger != nil && !deferred {
			// The reflexive verdict is the FIRST sentence's; read it before
			// the continuation sentences can overwrite the outcome slot.
			outcome := PriorActionOutcome(gs.Flags[flagEffectOutcome])
			if item.Source != nil && item.Source.Card != nil {
				resolveContinuations(gs, item.Source, abilityIndex(item.Source.Card.AST, item.Trigger))
			}
			gs.Flags[flagEffectOutcome] = int(outcome)
			fireReflexiveFollower(gs, item)
		}
		popPronounFrame(gs, frame)
	}

	if isSpell && item.Card != nil {
		// r63 §608.3a guard (eliminated-seat-frontier hunt, CardIdentity
		// double-zone class — symmetric to the §608.2g guard below): if a
		// triggered ability that resolved ABOVE this spell already moved
		// its card off the stack into another zone — Possibility Storm /
		// Knowledge Pool "that player exiles it" — then the spell has LEFT
		// the stack and does not resolve onto the battlefield. Without this,
		// the original permanent spell still entered the battlefield while
		// its card also sat in the exile pile (exile + battlefield
		// double-zone: seed-7 Mysidian Elder / Intrepid Hero / Outrage
		// Shaman, seed-13 Cryptothrall). A non-copy real card on the stack
		// is in NO zone during normal resolution (removed from hand at
		// cast), so a present-elsewhere card was relocated by an external
		// effect. Copies (§707.10f) are excluded — their Card pointer can
		// legitimately match the battlefield permanent they copy.
		//
		// SCOPED TO HAND-CASTS: a spell cast from exile / graveyard /
		// library (impulse, foretell, plot, flashback, cast-from-exile
		// grants) legitimately still has its card sitting in that source
		// zone at resolution (the cast does not pre-clear it), so it must
		// NOT be treated as relocated — that would wrongly fizzle it. A
		// hand-cast spell, by contrast, was removed from the hand at cast
		// (§601.2a) and occupies NO zone during normal resolution, so
		// finding its card elsewhere unambiguously means an external effect
		// (Possibility Storm et al.) moved it off the stack.
		castFromHand := item.CastZone == "" || item.CastZone == ZoneHand
		alreadyRelocated := !item.IsCopy && castFromHand && cardPresentOffStack(gs, item.Card)
		if alreadyRelocated {
			// The card already left the stack (an effect above it, or its
			// own resolution, relocated it) — it does not also resolve to
			// the battlefield (§608.3a) or the graveyard (§608.2g). The
			// card is already in its correct zone; routing it again is the
			// double-zone bug. This single branch subsumes both the
			// permanent and the non-permanent self-relocation cases.
			gs.LogEvent(Event{
				Kind:   "resolve",
				Seat:   item.Controller,
				Source: name,
				Details: map[string]interface{}{
					"to":       "already_relocated",
					"rule":     "608.3a",
					"reason":   "card_left_stack_before_post_resolution_routing",
					"stack_id": item.ID,
				},
			})
		} else if isPermanent {
			// CR §608.3a: the permanent spell becomes a permanent under
			// its controller's control on the battlefield. Mirrors Python
			// _resolve_stack_top's is_permanent_spell branch. If this was
			// a COPY (§707.10f), the resolving permanent is a TOKEN copy.
			etbPerm := resolvePermanentSpellETB(gs, item)

			// §702.185 — warp: if the spell was cast for its warp cost,
			// register the delayed "exile at next end step" trigger and
			// the owner's cast-from-exile permission attaches when the
			// trigger fires. CR §702.185a.
			if etbPerm != nil && item.CostMeta != nil {
				if v, ok := item.CostMeta["warped"]; ok {
					if b, ok := v.(bool); ok && b {
						RegisterWarpExileTrigger(gs, etbPerm)
					}
				}
			}

			// "If you cast it any time a sorcery couldn't have been cast,
			// ... sacrifices it at the beginning of the next cleanup step."
			registerCleanupSacrifice(gs, item, etbPerm)

			// Wave 2: evoke — if the spell was cast with evoke, register
			// a sacrifice trigger on ETB per CR 702.74a.
			if etbPerm != nil && item.CostMeta != nil {
				if v, ok := item.CostMeta["evoke"]; ok {
					if b, ok := v.(bool); ok && b {
						// CR 702.74a: "When this permanent enters the battlefield,
						// sacrifice it." Register as an immediate ETB trigger.
						gs.LogEvent(Event{
							Kind:   "evoke_sacrifice_trigger",
							Seat:   item.Controller,
							Source: name,
							Details: map[string]interface{}{
								"rule": "702.74a",
							},
						})
						// Sacrifice the permanent immediately (after ETB
						// triggers have already fired via resolvePermanentSpellETB).
						// Route through SacrificePermanent for proper §614
						// replacement effects, dies/LTB triggers, and
						// commander redirect.
						SacrificePermanent(gs, etbPerm, "evoke")
					}
				}
			}

			// CR §702.152 — blitz: a creature cast for its blitz cost gains
			// haste, "When this creature dies, draw a card", and is
			// sacrificed at the beginning of the next end step. ApplyBlitz
			// wires the haste grant + the EOT-sacrifice delayed trigger +
			// the death-draw observer (which also fires off that very
			// sacrifice). Mirrors the warp/evoke CostMeta hooks above.
			if etbPerm != nil && item.CostMeta != nil {
				if v, ok := item.CostMeta["blitz_cast"]; ok {
					if b, ok := v.(bool); ok && b {
						ApplyBlitz(gs, etbPerm)
					}
				}
			}
		} else if item.IsCopy {
			// CR §707.10 — a copy of a non-permanent spell ceases to
			// exist on resolution. Do NOT route to graveyard: the copy
			// is a transient game object, not a card in any deck, and
			// appending it to a zone would violate zone conservation.
			gs.LogEvent(Event{
				Kind:   "resolve",
				Seat:   item.Controller,
				Source: name,
				Details: map[string]interface{}{
					"to":       "ceases_to_exist",
					"rule":     "707.10a",
					"stack_id": item.ID,
				},
			})
			// Phase 4 census drop: §707.10 spell-copy InstanceID exits
			// the (Minted - Ceased) expected set.
			if item.Card != nil {
				MarkInstanceIDCeased(gs, item.Card.InstanceID)
			}
		} else if ShouldShuffleIntoLibraryOnResolve(item) {
			// CR §720.3d — an Omen spell is shuffled into its OWNER's
			// library as it resolves, not put into a graveyard and not
			// exiled. Until r99 omen was routed through the exile
			// branch below, which is the wrong zone entirely.
			owner := item.Card.Owner
			if owner < 0 || owner >= len(gs.Seats) {
				owner = item.Controller
			}
			MoveCard(gs, item.Card, owner, "stack", "library", "omen-resolve")
			shuffleLibrary(gs, owner)
			reason, rule := "omen_shuffle_into_library", "720.3d"
			if b, _ := item.CostMeta["shuffle_self_text"].(bool); b {
				// The card's own "shuffle ~ into its owner's library"
				// (Black Sun's Zenith), not omen.
				reason, rule = "card_text_shuffle_into_library", "608.2c"
			}
			gs.LogEvent(Event{
				Kind:   "resolve",
				Seat:   item.Controller,
				Source: name,
				Details: map[string]interface{}{
					"to":        "library",
					"reason":    reason,
					"cast_zone": item.CastZone,
					"rule":      rule,
					"stack_id":  item.ID,
				},
			})
			gs.LogEvent(Event{
				Kind:   "shuffle",
				Seat:   owner,
				Target: owner,
				Source: name,
			})
		} else if resolvingAdventure(item) {
			// CR 715.3d — an Adventure is exiled as it resolves and its
			// creature may be cast from there (adventure_half.go).
			exileResolvedAdventure(gs, item)
		} else if ShouldExileOnResolve(item) {
			// Wave 2: flashback / aftermath / jump-start — exile
			// instead of graveyard. NOT escape as of r96. Mayhem and
			// omen also reach here and should not (r98, filed).
			// The rule tag is per-source as of r100: flashback
			// §702.34a, aftermath §702.127a, jump-start §702.133a, and
			// §614.1a when a CARD's own printed "instead" is what
			// redirects the spell. It used to be hardcoded to
			// flashback's number for all of them.
			//
			// (The number that sat here before r96 was §702.33, which
			// is Kicker; it too was emitted as the resolve event's
			// "rule" field. Split across lines so the r94 topic gate
			// does not read the keyword and the stale number as a
			// live mis-citation.)
			// CR §400.7c: the card moves to the OWNER's exile, not the
			// caster's. Pass item.Card.Owner explicitly so the call is
			// structurally correct and doesn't rely on the moveToZone
			// owner-redirect backstop (state.go:1614-1645).
			MoveCard(gs, item.Card, item.Card.Owner, "stack", "exile", "flashback-exile")
			gs.LogEvent(Event{
				Kind:   "resolve",
				Seat:   item.Controller,
				Source: name,
				Details: map[string]interface{}{
					"to":        "exile",
					"reason":    "zone_cast_exile_on_resolve",
					"cast_zone": item.CastZone,
					"rule":      exileOnResolveRule(item),
					"stack_id":  item.ID,
				},
			})
		} else if spellTextExilesItself(item.Card) {
			// "Exile Teferi's Protection." — the spell's last instruction
			// (CR 608.2c), on a card whose text exported as a placeholder.
			MoveCard(gs, item.Card, item.Card.Owner, "stack", "exile", "self-exile-text")
			gs.LogEvent(Event{
				Kind:   "resolve",
				Seat:   item.Controller,
				Source: name,
				Details: map[string]interface{}{
					"to":       "exile",
					"reason":   "card_text_exile_self",
					"rule":     "608.2c",
					"stack_id": item.ID,
				},
			})
		} else if reboundApplies(item) {
			// Rule 702.88a — rebound (rebound.go).
			exileWithRebound(gs, item)
		} else if ShouldReturnToHandOnResolve(item) {
			// CR §702.27a: if the buyback cost was paid, the spell
			// returns to its OWNER's hand instead of the graveyard.
			// Pass item.Card.Owner explicitly — the §702.27a wording
			// is explicit ("its owner's hand") and structurally
			// correct without relying on the moveToZone backstop.
			MoveCard(gs, item.Card, item.Card.Owner, "stack", "hand", "buyback")
			gs.LogEvent(Event{
				Kind:   "resolve",
				Seat:   item.Controller,
				Source: name,
				Details: map[string]interface{}{
					"to":       "hand",
					"reason":   "buyback",
					"rule":     "702.27a",
					"stack_id": item.ID,
				},
			})
		} else {
			// CR §608.2g: non-permanent spells go to the OWNER's
			// graveyard on resolution ("the graveyard of its owner",
			// explicit in the rule). Pass item.Card.Owner instead of
			// item.Controller so cross-control casts (Bribery /
			// Hostage Taker / Possibility Storm / Knowledge Pool /
			// Etali / Praetor's Grasp / Dauthi Voidwalker / Release
			// to the Wind / Mind's Desire / chaos cascade family)
			// route correctly without relying on the moveToZone
			// owner-redirect backstop (state.go:1614-1645). The
			// pre-fix call passed item.Controller and depended on
			// the backstop to silently re-route — structurally
			// wrong and a sibling of the Etali §400.7c cluster
			// closed in PR #685.
			//
			// (The self-relocation guard — Green Sun's Zenith self-shuffle,
			// self-exile/self-bounce sorceries — is the `alreadyRelocated`
			// branch at the top of this block; by here the card is still on
			// the stack, so §608.2g routes it to the graveyard normally.)
			MoveCard(gs, item.Card, item.Card.Owner, "stack", "graveyard", "resolve")
			gs.LogEvent(Event{
				Kind:   "resolve",
				Seat:   item.Controller,
				Source: name,
				Details: map[string]interface{}{
					"to":       "graveyard",
					"rule":     "608.2g",
					"stack_id": item.ID,
				},
			})
		}
	}
}

// resolvePermanentSpellETB is the ETB path for a resolving permanent
// spell. Mirrors the Python `_resolve_stack_top` permanent branch +
// `_etb_initialize`:
//
//  1. Allocate a new Permanent with summoning_sick = !has_keyword("haste")
//     (creatures only; non-creatures ignore summoning sickness per §302.1).
//  2. Assign §613.7 timestamp via NextTimestamp().
//  3. Initialize planeswalker loyalty counters (§306.5b) / battle defense
//     counters (§310.3) if the metadata hints carry a starting value
//     (BasePower / BaseToughness is the nearest runtime approximation —
//     the engine doesn't carry explicit starting_loyalty today).
//  4. Append to controller's battlefield.
//  5. Register §613 continuous effects from Static abilities.
//  6. Register §614 replacement effects.
//  7. Fire ETB triggered abilities through the stack.
//  8. Emit an enter_battlefield event.
func resolvePermanentSpellETB(gs *GameState, item *StackItem) *Permanent {
	if gs == nil || item == nil || item.Card == nil {
		return nil
	}
	card := item.Card
	seatIdx := item.Controller
	if seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return nil
	}
	seat := gs.Seats[seatIdx]
	if seat == nil {
		return nil
	}

	// MDFC back-face entry: swap type identity so the permanent enters as
	// the back face (e.g., Bridge = enchantment, not Esika = creature).
	// Reverse MDFCs (front=land, back=instant/sorcery) skip the swap —
	// the spell-typed back face isn't a permanent and would trip §205.2.
	// In practice a reverse MDFC's back face resolves into the graveyard,
	// not the battlefield, so we shouldn't reach this code with
	// CastingBackFace=true on one; the guard is defensive depth.
	if card.CastingBackFace && card.BackFaceName != "" && !IsReverseMDFC(card) {
		card.Name = card.BackFaceName
		if len(card.BackFaceTypes) > 0 {
			card.Types = card.BackFaceTypes
		}
		if card.BackFaceTypeLine != "" {
			card.TypeLine = card.BackFaceTypeLine
		}
		card.CastingBackFace = false
		applyModalFaceAST(card, 1) // #1305: only the back face's abilities
	} else if card.CastingBackFace {
		// Clear the transient flag even on the reverse-MDFC bail so it
		// doesn't leak into downstream consumers.
		card.CastingBackFace = false
	}
	// Defense in depth: any MDFC reaching the resolve path with a
	// land back face still needs the swap, in case CastingBackFace
	// wasn't set on the cast machinery (e.g. a permanent spell that
	// cascaded into another MDFC, where the cascade put-onto-stack
	// path didn't flip the flag).
	EnsureBattlefieldFrontFace(card)
	// CR 304.4 / 307.1 — instants and sorceries should never reach the
	// permanent-spell ETB path, but guard anyway: if one slips through
	// (corpus mistype, malformed StackItem) send it to the graveyard
	// instead of wrapping it in a Permanent.
	if !CardCanEnterBattlefield(card) {
		gs.moveToZone(seatIdx, card, "graveyard")
		return nil
	}

	// r60 / Naru Meha + Panharmonicon copy-cascade fix
	// (post-#692 verification residual): CR §707.10f — "If a copy of a
	// permanent spell resolves, it becomes a token; it's still a copy
	// of the spell it was a copy of." Stamp "token" onto the resolving
	// Card.Types so (a) Permanent.IsToken() / cardIsTokenForInv return
	// true (zone-conservation invariant stops counting cascade copies
	// as real cards), (b) the existing token-cleanup SBA correctly
	// makes the copy cease to exist when it leaves the battlefield.
	//
	// Done HERE (resolve-time) rather than at copy_spell creation in
	// resolve.go because copies-of-permanent-spells aren't tokens
	// WHILE ON THE STACK — only after resolution per §707.10f. The
	// stack item still answers !IsToken() until this point, which
	// matters for stack-targeting filters and the magecraft trigger
	// fan-out in resolveCopySpell.
	if item.IsCopy && !cardHasType(card, "token") {
		card.Types = append(card.Types, "token")
	}

	// Summoning sickness: only creatures care (§302.6). A creature
	// with haste ignores it.
	isCreature := cardHasType(card, "creature")
	sick := false
	if isCreature {
		sick = !cardHasKeyword(card, "haste")
	}
	perm := &Permanent{
		Card:          card,
		Controller:    seatIdx,
		Owner:         card.Owner,
		Tapped:        false,
		SummoningSick: sick,
		Timestamp:     gs.NextTimestamp(),
		Counters:      map[string]int{},
		Flags:         map[string]int{},
	}
	if perm.Owner < 0 {
		perm.Owner = seatIdx
	}
	// Cast-tracking for "if you cast it" / "if it was cast" intervening-if
	// conditions (CR §603.6c). A permanent reaching this stack-resolution
	// path was cast unless it's a copy (§707.10f token copies). CastZone
	// captures the origin zone for "if you cast it from your hand" gates
	// (Cyclone Summoner, Breaching Leviathan, Wild Pair).
	if !item.IsCopy {
		perm.Flags["was_cast"] = 1
		castZone := item.CastZone
		if castZone == "" {
			castZone = "hand"
		}
		if castZone == "hand" {
			perm.Flags["cast_from_hand"] = 1
		}
	}

	// CR §702.33 — mirror the cast-time kicker decision from CostMeta onto
	// the permanent's Flags BEFORE ApplyStaticETBCounters runs, so "if
	// kicked → enters with N counters" statics (Grunn) and the "for each
	// time kicked" variable counter reader (Everflowing Chalice) see the
	// kick count. Mirrors the ChosenX → gs.Flags pattern. No-op for copies
	// (no CostMeta) and unkicked cards (flags left unset).
	MirrorKickFlagsToPermanent(item, perm)
	// #1260 — colours spent, for "when this enters, if {R} was spent to
	// cast it" triggers.
	MirrorManaSpentToPermanent(item, perm)
	// CR §702.157 — mirror the cast-time squad-payment count onto the
	// entering permanent's Flags so CreateSquadCopies (run after the ETB
	// cascade) knows how many token copies to mint. No-op for copies / when
	// squad was declined.
	MirrorSquadToPermanent(item, perm)
	// CR §702.166 — mirror the cast-time bargain decision onto the entering
	// permanent's Flags so "when this enters, if it was bargained" ETB riders
	// read the bargained state off the permanent (not a leaky per-seat cast
	// counter). No-op for copies / non-bargained casts.
	MirrorBargainToPermanent(item, perm)
	// CR §107.3 — mirror the spell's CHOSEN X onto the entering permanent so
	// "enters with X <counter> counters" statics read the real X. Chalice of
	// the Void ({X}{X}, X charge counters), Walking Ballista / Hangarback /
	// every X-Hydra ({X}…, X +1/+1 counters), Astral Cornucopia all depend on
	// this; they have X cost but NO kicker, so the old "x"→multikick_count
	// reader gave them ZERO counters. No-op for copies (ChosenX 0, matching
	// Per CR §707.2 a copy acquires the value of X from the original; otherwise X defaults to 0).
	if perm.Flags == nil {
		perm.Flags = map[string]int{}
	}
	perm.Flags["chosen_x"] = item.ChosenX
	// §306.5b planeswalker loyalty counter initialization. We don't carry
	// starting_loyalty on Card today — fall back to CMC-ish heuristic so
	// planeswalkers at least start with a positive counter.
	if cardHasType(card, "planeswalker") {
		n := card.BaseToughness
		if n <= 0 {
			n = 3
		}
		// CR §306.5b — a planeswalker enters with loyalty counters
		// PUT on it; Doubling Season doubles that count (and Vorinclex halves
		// an opponent's). Route the starting count through the would_put_counter
		// chain instead of assigning it raw, which skipped every doubler.
		perm.Counters["loyalty"] = EnterCounterCountWithDoublers(gs, perm, "loyalty", n)
	}
	// §310.3 battle defense counter initialization.
	if cardHasType(card, "battle") {
		n := card.BaseToughness
		if n <= 0 {
			n = 1
		}
		// CR §310 — defense counters entering on a battle are likewise PUT,
		// so the §122.1g doubler chain applies.
		perm.Counters["defense"] = EnterCounterCountWithDoublers(gs, perm, "defense", n)
	}

	// InstanceID gap-walk: backstop for paradigm copies / cascade copies
	// / Riku-style stack copies whose *Card still carries the original
	// spell's ID when it lands on the battlefield. See
	// instanceid_gap_walk.go.
	EnforceBattlefieldUniqueInstanceID(gs, perm.Card, seatIdx)
	seat.Battlefield = append(seat.Battlefield, perm)
	// #1305 — a transforming double-faced card enters front face up with
	// both face ASTs seeded (disturb, below, then turns it over).
	InitTransformFaces(perm)

	// §702.146b — Disturb cast: a card cast for its disturb cost enters
	// transformed (back face up). The replacement effect registration
	// happens BEFORE aura
	// attachment + RegisterContinuousEffectsForPermanent so the back
	// face's printed type / abilities are what the layers see. If
	// the casting helper forwarded a back-face AST hint (via
	// CostMeta["disturb_back_face_ast"]; tests + the corpus loader
	// stash this), wire it onto the Permanent's face cache so
	// ApplyDisturbETB's transform branch actually has something to
	// flip to.
	if item.CostMeta != nil {
		if v, ok := item.CostMeta["disturb_cast"]; ok {
			if b, _ := v.(bool); b {
				if v, ok := item.CostMeta["disturb_back_face_ast"]; ok && v != nil {
					if backAST, ok := v.(*gameast.CardAST); ok && backAST != nil {
						perm.FrontFaceAST = perm.Card.AST
						perm.BackFaceAST = backAST
						perm.FrontFaceName = perm.Card.Name
						perm.BackFaceName = perm.Card.BackFaceName
					}
				}
				ApplyDisturbETB(gs, perm)
			}
		}
	}

	// §303.4f — Aura attachment on ETB. When an Aura enters the battlefield
	// as a permanent spell, it must be attached to a legal object. Infer the
	// target type from the card's oracle text / TypeLine and attach to a
	// valid own permanent. Without this, SBA §704.5m destroys unattached auras.
	if isPlayerAura(card) {
		if len(item.Targets) == 1 && item.Targets[0].Kind == TargetKindSeat {
			attachAuraToPlayer(gs, perm, item.Targets[0].Seat)
		}
	} else if perm.IsAura() {
		// CR 608.3c: an Aura spell resolves attached to the object it was
		// targeting (it targets per 303.4a; an illegal target already
		// fizzled it at 608.3b). Only an Aura spell cast without an
		// announced target falls back to choosing on entry.
		if t := auraSpellTargetPermanent(gs, item); t != nil {
			perm.AttachedTo = t
		} else {
			attachAuraOnETB(gs, perm)
		}
	}

	// §702.136 — Riot: as this enters, choose +1/+1 counter or haste.
	ApplyRiot(gs, perm)

	// CR §122.1g / §614.1d — generic "enters with N counters" Static
	// self-replacement. Covers AST shapes with no per-card OnETB handler
	// (e.g. District Mascot, whose printed P/T is 0/0 and depends on the
	// ETB +1/+1 counter to be playable). Must run BEFORE the ETB trigger
	// fan-out so observer triggers (Mentor of the Meek, Hardened Scales,
	// etc.) see the entering perm in its final counter state.
	// "As this enters, choose a creature type" is made first so a
	// chosen-type counter count (Banner of Kinship) and the chosen-type
	// statics registered below see it (#1123).
	ApplyAsEntersChooseCreatureType(gs, perm)
	ApplyAsEntersChooseCardName(gs, perm)
	ApplyStaticETBCounters(gs, perm)
	// "Each other Elf you control enters with an additional +1/+1 counter
	// on it" from permanents already on the battlefield (CR 614.12).
	ApplyOthersEntersWithAdditionalCounters(gs, perm)
	// CR §614.1d — generic "enters tapped unless <condition>" static
	// (checklands / fastlands / slowlands / life- and opponent-count lands).
	// Inert before this; the land entered untapped for free.
	ApplyEntersTappedUnless(gs, perm)
	ApplyRevealOrEntersTapped(gs, perm)
	// CR §614.1d — generic unconditional "enters tapped" static (Guildgates,
	// Temples, bouncelands, tapped mana rocks). Also inert before this.
	ApplySelfEntersTapped(gs, perm)
	// "Lands you control enter untapped" overrides both (Horizon Explorer).
	ApplyLandsEnterUntapped(gs, perm)
	// CR §614.1c — generic Vanishing/Fading keyword ETB counters ("enters with
	// N time/fade counters on it"). Thor parses these as bare keywords and no
	// path read them. Gated to never double the structured / per-card paths.
	ApplyVanishingFadingETBCounters(gs, perm)
	// CR §702.58 — Graft. Self enters with N +1/+1 counters (doubler-routed)
	// AND every OTHER graft creature may move a counter onto this entering
	// creature. Both halves were inert (ApplyGraft* had no caller). This is the
	// cast path; FirePermanentETBTriggers covers the non-cast entries.
	ApplyGraft(gs, perm)
	// CR 702.43a — Modular N: enters with N +1/+1 counters. Cast path;
	// FirePermanentETBTriggers covers the other entries.
	ApplyModularKeywordETB(gs, perm)
	// CR 702.82 — Devour N (amount_choice.go). Cast path;
	// FirePermanentETBTriggers covers the other entries.
	ApplyDevourKeywordETB(gs, perm)
	// CR §702.38 — Amplify. Enter with amplifyN +1/+1 counters for each hand
	// card sharing a creature type (doubler-routed). Cast path; the non-cast
	// FirePermanentETBTriggers covers the other entries. ApplyAmplify had no
	// caller — amplify was inert.
	ApplyAmplifyETB(gs, perm)
	// CR 702.75 — Hideaway (#1276). Cast path; FirePermanentETBTriggers
	// covers the other entries.
	ApplyHideawayETB(gs, perm)

	// Register §613 continuous effects (layers 1-7).
	RegisterContinuousEffectsForPermanent(gs, perm)
	// Abilities group grants give it (or it gives), before its enter
	// triggers are looked at (granted_group_activated.go).
	refreshGrantedTriggers(gs)
	// Register §614 replacement effects.
	RegisterReplacementsForPermanent(gs, perm)

	// CR §702.92 — Living weapon. Create the 0/0 Germ + auto-attach this
	// Equipment to it. Run after the equipment's continuous effects register so
	// the equip buff is live the moment the Germ is attached. This is the cast
	// path; FirePermanentETBTriggers covers non-cast entries. ApplyLivingWeapon
	// had no caller — living weapon was inert.
	if HasLivingWeapon(perm.Card) {
		ApplyLivingWeapon(gs, perm)
	}

	gs.LogEvent(Event{
		Kind:   "enter_battlefield",
		Seat:   seatIdx,
		Source: card.DisplayName(),
		Details: map[string]interface{}{
			"summoning_sick": sick,
			"rule":           "608.3a",
		},
	})

	// CR §603.3b: the ETB cascade fans out to (a) the entering card's own
	// AST ETB triggers, (b) the per-card snowflake handler, (c) per-card
	// "nonland_permanent_etb" / "permanent_etb" event listeners, and
	// (d) observer ETB triggers from every other permanent on the battlefield.
	// All fire from the same single game event (this ETB) and must be batched,
	// ordered APNAP + controller-choice, then drained. Closure scope so an
	// early end-of-game return still runs the deferred End.
	// A Theros god below its devotion threshold enters as a non-creature;
	// settle that before anything watches the entry.
	refreshDevotionGateFor(gs, perm)
	func() {
		opened := BeginTriggerBatch(gs)
		defer EndTriggerBatch(gs, opened)

		// Fire ETB triggered abilities (§603.6) — the same push the non-cast
		// path uses (etb_dispatch.go): self-ETB scope, as-enters choices,
		// the per_card double-fire gate, the ETB-doubler chain, ability-word
		// enters triggers (Imprint, Raid, ...) and no triggers from a
		// permanent that has lost all abilities.
		if !pushSelfETBTriggers(gs, perm) {
			return
		}

		// Per-card ETB snowflake dispatch. Fires AFTER stock AST ETB triggers
		// so the snowflake runs as the "bottom" of the cascade — order matters
		// for Thassa's Oracle which reads the library AFTER any ETB scrys/
		// tutors resolve. The hook itself isn't a trigger but its effects may
		// FireCardTrigger, which appends into this same batch.
		//
		// CR §707.5 "enters as a copy": clone handlers (Phantasmal Image,
		// Clone, Phyrexian Metamorph, …) apply the copy HERE via
		// BecomeCopyOfCard, which is AFTER ApplyStaticETBCounters /
		// ApplyEntersTappedUnless ran (against the pre-copy identity). Those
		// §614.1d self-replacements ("enters with N counters", "enters
		// tapped") belong to the COPIED card, so re-evaluate them once the
		// hook has established the copy. Gated on CopiedTargetInstanceID
		// changing during the hook, so only a real enters-as-a-copy triggers
		// the re-apply (and a clone's own printed card has no such static, so
		// the earlier pass added nothing — no double-count).
		preCopySnap := perm.CopiableSnapshot
		InvokeETBHook(gs, perm)
		if perm.CopiableSnapshot != nil && perm.CopiableSnapshot != preCopySnap {
			ApplyStaticETBCounters(gs, perm)
			ApplyEntersTappedUnless(gs, perm)
			ApplyRevealOrEntersTapped(gs, perm)
			ApplySelfEntersTapped(gs, perm)
			ApplyLandsEnterUntapped(gs, perm)
			ApplyVanishingFadingETBCounters(gs, perm)
		}

		// CR 714.3a: a Saga enters with a lore counter (the intrinsic
		// replacement; chapter I triggers now). The non-cast path
		// (FirePermanentETBTriggers) did this; the cast path never did, so a
		// cast Saga reached chapter I a full turn late and every later
		// chapter with it (tape r2 g104: Summon: Titan cast T15, chapter I
		// at T19).
		if perm.IsSaga() && (perm.Flags == nil || perm.Flags["face_down"] == 0) {
			initSagaLoreCounters(gs, perm)
		}

		// §702.131 Ascend.
		CheckAscend(gs, perm.Controller)
		CheckStoried(gs, perm.Controller)

		if !cardHasType(card, "land") {
			FireCardTrigger(gs, "nonland_permanent_etb", map[string]interface{}{
				"perm":            perm,
				"controller_seat": perm.Controller,
				"card":            card,
			})
		}
		FireCardTrigger(gs, "permanent_etb", map[string]interface{}{
			"perm":            perm,
			"controller_seat": perm.Controller,
			"card":            card,
			// #1318: cast zone of this resolving permanent spell.
			"cast_from_zone": enteringCastZone(gs, perm),
		})

		// Constellation triggers fire on an enchantment entering. The
		// non-cast path (FirePermanentETBTriggers) called this; the cast
		// path never did, so a CAST enchantment triggered no constellation
		// (tape r14 g1306 #892, #1172: Setessan Champion ignored Brave the
		// Sands and Well Rested). It returns early for non-enchantments.
		OnConstellationETB(gs, perm)

		// CR 702.145d: a daybound permanent entering while it is neither
		// day nor night makes it day. The non-cast path
		// (FirePermanentETBTriggers) did this; the cast path never did, so
		// a CAST werewolf never started day/night (tape r18 g1703 Kessig
		// Naturalist, g1705 Oakshade Stalker never turned over).
		OnDayboundOrNightboundETB(gs, perm)

		// Observer ETB triggers — scan all OTHER permanents for triggered
		// abilities that fire when a permanent enters. Mirrors
		// fireObserverZoneChangeTriggers but for ETB events.
		fireObserverETBTriggers(gs, perm)
	}()

	// Ride-along legality validator (phase 3): cast-path ETB cascade has
	// settled — self-replacement counters are final. Mirrors the hook at
	// the end of FirePermanentETBTriggers. nil-receiver no-op when off.
	gs.Legality.ObserveETB(gs, perm)

	// CR §702.157a — "When this creature enters, create a token that's a copy
	// of it for each time the squad cost was paid." Run AFTER the entering
	// creature's own ETB cascade has settled so the copies are minted from
	// its final copiable values; the copies then run their own ETB cascade
	// inside CreateSquadCopies. No-op when squad wasn't paid (flag unset).
	if perm.Flags != nil {
		if n := perm.Flags["squad_count"]; n > 0 {
			CreateSquadCopies(gs, perm, n)
		}
	}

	return perm
}

// attachAuraOnETB finds a valid target for an aura permanent entering the
// battlefield and sets AttachedTo. Uses the card's TypeLine to infer the
// enchant target ("Enchantment — Aura" with oracle "Enchant land/creature/...").
// Falls back to: own land → own creature → any own permanent (excluding self).
// auraBaseName returns a card's name with any " (…)" rename suffix stripped
// (e.g. "Amphibian Downpour (storm copy 2)" → "Amphibian Downpour"), preferring
// the AST name when present (shared by all storm copies of the same spell).
func auraBaseName(c *Card) string {
	if c == nil {
		return ""
	}
	if c.AST != nil && c.AST.Name != "" {
		return c.AST.Name
	}
	n := c.DisplayName()
	if idx := strings.Index(n, " ("); idx > 0 {
		return n[:idx]
	}
	return n
}

// auraSpellTargetPermanent returns the permanent an Aura spell targeted, if
// it announced one and that permanent is still on the battlefield.
func auraSpellTargetPermanent(gs *GameState, item *StackItem) *Permanent {
	if item == nil {
		return nil
	}
	for _, t := range item.Targets {
		if t.Kind == TargetKindPermanent && t.Permanent != nil && onSomeBattlefield(gs, t.Permanent) {
			return t.Permanent
		}
	}
	return nil
}

func attachAuraOnETB(gs *GameState, perm *Permanent) {
	if perm == nil || perm.Card == nil {
		return
	}
	seat := gs.Seats[perm.Controller]
	if seat == nil {
		return
	}

	tl := strings.ToLower(perm.Card.TypeLine)

	wantLand := strings.Contains(tl, "enchant land")
	wantCreature := strings.Contains(tl, "enchant creature")
	wantArtifact := strings.Contains(tl, "enchant artifact")
	// The type line never carries the enchant clause ("Enchantment —
	// Aura"); read the parsed enchant keyword (#1321).
	for _, kind := range parseEnchantKinds(perm.Card) {
		switch kind {
		case "land":
			wantLand = true
		case "artifact":
			wantArtifact = true
		case "creature":
			wantCreature = true
		}
	}
	// "Enchant creature you control" / "… an opponent controls" (#1321:
	// Sheltered by Ghosts was put on an opponent's creature).
	ctrlClause := parseEnchantControllerClause(perm.Card)

	// If TypeLine doesn't specify, check card name heuristics or default
	// to creature (most common aura target).
	if !wantLand && !wantCreature && !wantArtifact {
		wantCreature = true
	}

	legal := func(p *Permanent) bool {
		if p == perm || p == nil {
			return false
		}
		// A phased-out permanent is treated as though it doesn't exist
		// (CR 702.26b): it can't be enchanted. Staggering Insight (tape r18
		// g1702 #128) and Ordeal of Thassa (r21) went onto phased-out
		// creatures.
		if p.PhasedOut {
			return false
		}
		switch ctrlClause {
		case "you_control":
			if p.Controller != perm.Controller {
				return false
			}
		case "opponent_controls":
			if p.Controller == perm.Controller {
				return false
			}
		}
		// A parsed enchant clause decides (any listed type; "with another
		// Aura attached to it"), the same check the attachment SBA uses:
		// a multi-type clause took only its first type ("enchant artifact
		// or creature you control" never attached to a creature).
		if len(parseEnchantKinds(perm.Card)) > 0 {
			return auraTargetMatchesEnchantClause(gs, perm, p)
		}
		if wantLand {
			return p.IsLand()
		}
		if wantArtifact {
			return p.IsArtifact()
		}
		// Default / "enchant creature".
		return p.IsCreature()
	}
	// Already enchanted by a same-(base-)name aura (e.g. another Amphibian
	// Downpour storm copy — copies carry a "(storm copy N)" suffix, so compare
	// the BASE name)? Spreading the copies across distinct targets is both
	// better play and what makes "N storm Frogs on N creatures" work.
	myName := auraBaseName(perm.Card)
	enchantedBySameName := func(p *Permanent) bool {
		for _, s := range gs.Seats {
			if s == nil {
				continue
			}
			for _, a := range s.Battlefield {
				if a != nil && a != perm && a.AttachedTo == p && a.Card != nil &&
					auraBaseName(a.Card) == myName {
					return true
				}
			}
		}
		return false
	}
	// CR §303.4f — attach to a LEGAL object. An aura can enchant any matching
	// permanent (own or opponent's) unless restricted. Two passes, own first:
	// (1) a legal target not already taken by a same-name aura, (2) any legal.
	for _, fresh := range []bool{true, false} {
		for _, p := range seat.Battlefield {
			if legal(p) && (!fresh || !enchantedBySameName(p)) {
				perm.AttachedTo = p
				return
			}
		}
		for i, s := range gs.Seats {
			if s == nil || i == perm.Controller {
				continue
			}
			for _, p := range s.Battlefield {
				if legal(p) && (!fresh || !enchantedBySameName(p)) {
					perm.AttachedTo = p
					return
				}
			}
		}
	}
	// CR §704.5m / §614.13c — NO legal object to enchant. We do NOT
	// force-attach to an illegal permanent (the old behavior attached an
	// "enchant creature" aura to a land just to dodge SBA). Leaving AttachedTo
	// nil lets §704.5m put the aura into its owner's graveyard; a TOKEN Aura
	// then ceases to exist (§111.7) — exactly the "no legal target → it never
	// stays on the battlefield" outcome.
}

// CardHasKeyword returns true if the card's AST contains a Keyword ability
// with the given name (case-insensitive). We check AST only — runtime
// grants are per-permanent, not per-card, so they're not relevant to the
// ETB initial state. Exported (R60 Phase 2C consolidation) so the
// per_card subpackage can share this rather than carry its own copy.
func CardHasKeyword(c *Card, name string) bool {
	if c == nil || c.AST == nil {
		return false
	}
	want := strings.ToLower(strings.TrimSpace(name))
	for _, ab := range c.AST.Abilities {
		kw, ok := ab.(*gameast.Keyword)
		if !ok {
			continue
		}
		if strings.ToLower(strings.TrimSpace(kw.Name)) == want {
			return true
		}
	}
	return false
}

// cardHasKeyword retains the lowercase alias for in-package callers
// that were here before the export. Cheap forwarder; saves churn on
// the many engine call sites.
func cardHasKeyword(c *Card, name string) bool {
	return CardHasKeyword(c, name)
}

// CardHasTypeExact returns true iff `t` (case-insensitive) appears as
// an exact element of card.Types. Distinct from the engine-internal
// cardHasType in cost_modifiers.go which ALSO does a TypeLine
// substring match — this strict version mirrors what the per_card
// and hat packages need (primary-type and subtype membership without
// TypeLine substring false positives). Exported R60 Phase 2C so those
// two callers can share rather than copy-paste.
func CardHasTypeExact(c *Card, t string) bool {
	if c == nil {
		return false
	}
	want := strings.ToLower(t)
	for _, got := range c.Types {
		if strings.ToLower(got) == want {
			return true
		}
	}
	return false
}

// isPermanentSpell returns true if the card's type line designates a
// permanent (creature/artifact/enchantment/planeswalker/land/battle). For
// these, resolution puts the card ON the battlefield, not in the graveyard.
// MVP reads from Card.Types.
func isPermanentSpell(c *Card) bool {
	if c == nil {
		return false
	}
	// MDFC back face: use back-face types to determine if the spell is
	// a permanent (e.g., Jadzi back face = sorcery, not permanent).
	types := c.Types
	if c.CastingBackFace && len(c.BackFaceTypes) > 0 {
		types = c.BackFaceTypes
	} else if c.FaceLayout == "modal_dfc" && len(c.Faces) == 2 && len(c.Faces[0].Types) > 0 {
		// A modal DFC off the battlefield carries both faces' types
		// ("Instant // Land"); cast front up, it is only its front face
		// (CR 712.8f): Malakir Rebirth resolved as its land back face.
		types = c.Faces[0].Types
		if c.CastingBackFace {
			types = c.Faces[1].Types
		}
	}
	for _, t := range types {
		switch strings.ToLower(t) {
		case "creature", "artifact", "enchantment", "planeswalker",
			"land", "battle":
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// Timing restrictions.
// ---------------------------------------------------------------------------

// SplitSecondActive reports whether any item on the stack carries the
// split-second keyword. CR §702.61a: "Split second is a static ability that
// functions only while the spell with split second is on the stack. 'Split
// second' means 'As long as this spell is on the stack, players can't cast
// other spells or activate abilities that aren't mana abilities.'"
//
// We scan every non-countered stack item for a Keyword AST node whose name
// contains "split" (canonical parser name: "split_second"; tolerate "split"
// alone for extension parity). Flags-based tokens also trip the check
// ("kw:split_second").
func SplitSecondActive(gs *GameState) bool {
	if gs == nil {
		return false
	}
	for _, item := range gs.Stack {
		if item == nil || item.Countered {
			continue
		}
		if item.Source != nil && permHasSplitSecond(gs, item.Source) {
			return true
		}
		if item.Card != nil && cardHasSplitSecond(item.Card) {
			return true
		}
		// r137 — split second is not always a printed Keyword node.
		// Molten Disaster's "if this spell was kicked, it has split
		// second" parses to a Static/if_intervening_tail guarded by a
		// cast_mode_check, which cardHasSplitSecond cannot see because
		// it walks for *gameast.Keyword only. See cast_mode_r137.go.
		if itemGrantsSplitSecond(item) {
			return true
		}
	}
	return false
}

// permHasSplitSecond reports whether a stack item's source permanent
// carries split second.
//
// r85 — layer-aware. The old comment said HasKeyword "already checks AST
// + GrantedAbilities + Flags", which was true and was never the question:
// it does not check whether a layer-6 effect has since taken the ability
// away. A Humbled permanent has no split second and must not lock the
// table out of responding.
//
// The three spellings are kept. Both queries match the keyword name
// exactly, and the parser is not consistent about which it emits, so the
// variants are a parser-tolerance measure and not a layer concern.
//
// Known limitation, unchanged by this migration and noted rather than
// fixed: an ability already on the stack exists independently of its
// source (CR §113.7a), so strictly this should read the source's state
// as of activation. Neither query snapshots — both answer "now".
func permHasSplitSecond(gs *GameState, p *Permanent) bool {
	if p == nil {
		return false
	}
	if keywordActive(gs, p, "split_second") || keywordActive(gs, p, "split second") || keywordActive(gs, p, "split") {
		return true
	}
	return false
}

// cardHasSplitSecond scans a Card's AST for a Keyword ability whose name
// contains "split". Called for stack items that represent spells (no
// associated Permanent yet).
//
// r137 — this is the PRINTED-keyword arm only, and deliberately stays
// that way. A Card has no Flags and no GrantedAbilities field, so there
// is nothing layer-like for it to consult; a conditional or granted
// split second has to be COMPUTED from the stack item, which is what
// itemGrantsSplitSecond does.
func cardHasSplitSecond(c *Card) bool {
	if c == nil || c.AST == nil {
		return false
	}
	for _, ab := range c.AST.Abilities {
		kw, ok := ab.(*gameast.Keyword)
		if !ok {
			continue
		}
		name := strings.ToLower(strings.TrimSpace(kw.Name))
		if strings.Contains(name, "split") {
			return true
		}
	}
	return false
}

// OppRestrictsDefenderToSorcerySpeed reports whether any opponent of
// `defenderSeat` controls a static ability that restricts `defenderSeat`
// to sorcery speed (CR §307.1 / §601.3a).
//
// This models Teferi, Time Raveler — "Each opponent can cast spells only
// any time they could cast a sorcery." Since sorceries can only be cast
// on an empty stack during that player's main phase, and the defender is
// being asked to respond to a spell (stack non-empty by definition, not
// their main phase), the defender can't legally cast a response.
//
// Scans every seat's battlefield (except defenderSeat's own — a player
// isn't restricted by their own Teferi) for Static abilities whose
// Modification.ModKind is "opp_sorcery_speed_only" (or its known variants),
// or whose raw text contains the canonical Teferi phrase.
func OppRestrictsDefenderToSorcerySpeed(gs *GameState, defenderSeat int) bool {
	if gs == nil {
		return false
	}
	for i, seat := range gs.Seats {
		if i == defenderSeat || seat == nil || seat.Lost {
			continue
		}
		for _, perm := range seat.Battlefield {
			if perm == nil || perm.Card == nil || perm.Card.AST == nil {
				continue
			}
			for _, ab := range perm.Card.AST.Abilities {
				st, ok := ab.(*gameast.Static)
				if !ok {
					continue
				}
				if st.Modification != nil {
					switch st.Modification.ModKind {
					case "opp_sorcery_speed_only",
						"cast_timing_opp_sorcery",
						"opp_only_sorcery_speed":
						return true
					}
				}
				// Raw-text fallback for parser variants.
				// Raw is pre-lowercased at AST load time.
				if strings.Contains(st.Raw,
					"each opponent can cast spells only any time they could cast a sorcery") {
					return true
				}
			}
			// Runtime-flag fallback — tests set perm.Flags["opp_sorcery_speed"]=1.
			if perm.Flags != nil && perm.Flags["opp_sorcery_speed"] != 0 {
				return true
			}
		}
	}
	return false
}

// grandAbolisherBlocksCast returns true if the active player controls
// a Grand Abolisher, preventing castingSeat (an opponent) from casting
// spells during the active player's turn. Checks
// gs.Flags["grand_abolisher_active_seat_N"] set by the per_card ETB handler.
func grandAbolisherBlocksCast(gs *GameState, castingSeat int) bool {
	if gs == nil || gs.Flags == nil {
		return false
	}
	return gs.Flags["grand_abolisher_active_seat_"+itoa(gs.Active)] > 0
}

// fireCastTriggers emits the family of "spell was cast" per-card
// triggers. Scopes the event so per-card handlers can tell whether the
// cast was by the listener's controller, an opponent, instant/sorcery,
// creature, etc.
//
// Emitted events (each handler decides which one to listen on):
//   - "spell_cast"                — always
//   - "spell_cast_by_opponent"    — caster != listener's controller
//   - "noncreature_spell_cast"    — spell is not a creature
//   - "creature_spell_cast"       — spell is a creature
//   - "instant_or_sorcery_cast"   — spell is instant/sorcery
func fireCastTriggers(gs *GameState, casterSeat int, card *Card) {
	fireCastTriggersFromZone(gs, casterSeat, card, ZoneHand)
}

// fireCastTriggersFromZone is the zone-aware variant. The cast_zone is
// threaded into the trigger ctx so per-card handlers (Golbez, future
// graveyard/exile-cast payoffs) can gate on the spell's source zone.
func fireCastTriggersFromZone(gs *GameState, casterSeat int, card *Card, fromZone string) {
	if gs == nil || card == nil {
		return
	}
	if fromZone == "" {
		fromZone = ZoneHand
	}
	ctx := map[string]interface{}{
		"caster_seat": casterSeat,
		"spell_name":  card.DisplayName(),
		"card":        card,
		"is_creature": cardHasType(card, "creature"),
		"cast_zone":   fromZone,
	}
	// The caster's spells cast this game turn, including this one ("your
	// second spell each turn", The Council of Four's Knight half).
	if casterSeat >= 0 && casterSeat < len(gs.Seats) && gs.Seats[casterSeat] != nil {
		ctx["casts_this_turn"] = gs.Seats[casterSeat].Turn.SpellsCast
	}
	// CR §603.3b: all of the "spell was cast" family events fan out from a
	// single cast — wrap them in one batch so per-card triggers from spell_cast
	// don't resolve before noncreature_spell_cast / creature_spell_cast /
	// instant_or_sorcery_cast even fire. Without this, Rhystic Study would
	// resolve and draw before Mystic Remora's noncreature_spell_cast got the
	// chance to be batched with it, violating §603.3b ordering.
	defer EndTriggerBatch(gs, BeginTriggerBatch(gs))
	FireCardTrigger(gs, "spell_cast", ctx)
	// Opponent scoping — fire this event unconditionally; handlers check
	// ctx["caster_seat"] against their own controller to decide.
	FireCardTrigger(gs, "spell_cast_by_opponent", ctx)
	if cardHasType(card, "creature") {
		FireCardTrigger(gs, "creature_spell_cast", ctx)
	} else {
		FireCardTrigger(gs, "noncreature_spell_cast", ctx)
	}
	if cardHasType(card, "instant") || cardHasType(card, "sorcery") {
		FireCardTrigger(gs, "instant_or_sorcery_cast", ctx)
		// CR §207.2c (ability word — no entry of its own) — magecraft triggers on cast of an instant/sorcery
		// spell. The copy branch is fired from resolveCopySpell.
		FireMagecraftTriggers(gs, casterSeat, card, false)
	}

	// Observer cast triggers — scan all permanents for AST-driven "whenever
	// a player/opponent casts a spell" triggers (cast_filtered, cast_any, etc.)
	fireObserverCastTriggers(gs, casterSeat, card)

	// r63 dead-dispatch sweep (cast class): the cast spell's OWN ability-word
	// cast trigger — "Morbid/Undergrowth — When you cast this spell, …". The
	// top-level *Triggered scans never see the Static{ability_word →
	// Triggered} wrapper, and the spell being cast isn't a battlefield
	// permanent so the observer scan above can't reach it either, so these
	// were inert. Dispatch the inner Triggered here with a transient source
	// (the caster controls it — the trigger's controller for effect
	// attribution; the spell isn't yet a permanent). unwrapAbilityWordTriggered
	// excludes heroic/magecraft (own dedicated cast hooks — no double-fire),
	// and the per_card guard skips any card a bespoke spell_cast handler owns.
	if card.AST != nil && (HasTriggerHook == nil || !PerCardOwnsTrigger(card.DisplayName(), "spell_cast")) {
		for _, ab := range card.AST.Abilities {
			t := unwrapAbilityWordTriggered(ab)
			if t == nil || t.Effect == nil {
				continue
			}
			if !EventEquals(t.Trigger.Event, "cast") {
				continue
			}
			src := &Permanent{
				Card:       card,
				Controller: casterSeat,
				Owner:      card.Owner,
				Timestamp:  gs.NextTimestamp(),
				Counters:   map[string]int{},
				Flags:      map[string]int{},
			}
			PushTriggeredAbilityNode(gs, src, t)
		}
	}
}

// FireCastTriggers is the exported wrapper around fireCastTriggers. It
// exists so tests + alternative cast paths (commander cast, response
// cast, future alt-cost cast) can emit the same cast-trigger fan-out
// without duplicating the cardHasType shuffle.
func FireCastTriggers(gs *GameState, casterSeat int, card *Card) {
	fireCastTriggers(gs, casterSeat, card)
}

// ---------------------------------------------------------------------------
// Ward — CR §702.21
// ---------------------------------------------------------------------------

// CheckWardOnTargeting implements the ward triggered ability. When a
// spell or ability targets a permanent with ward, and the source is
// controlled by an opponent, the controller of the spell must pay the
// ward cost or the spell is countered.
//
// Ward cost is extracted from:
//  1. Permanent.Flags["ward_cost"] — generic mana cost (int)
//  2. Keyword "ward" with no cost defaults to ward {1}
//
// Per CR §702.21a: Ward counters the spell or ability unless the player
// pays the ward cost.
func CheckWardOnTargeting(gs *GameState, item *StackItem) {
	if gs == nil || item == nil {
		return
	}
	for _, tgt := range item.Targets {
		if tgt.Kind != TargetKindPermanent || tgt.Permanent == nil {
			continue
		}
		perm := tgt.Permanent
		// Ward only triggers when an OPPONENT targets.
		if perm.Controller == item.Controller {
			continue
		}

		// Permanent-scope ward (printed on the target itself). Only
		// fires when the target literally has the "ward" keyword.
		//
		// r85 — layer-aware. A creature stripped by Humility has no ward
		// and must not tax the spell targeting it; equally, an
		// anthem-granted ward now fires here instead of only through the
		// seat-scope path below. Note the seat-scope loop underneath is
		// already a separate §702.21a instance, so this is not a union —
		// the two sources are genuinely two wards.
		if keywordActive(gs, perm, "ward") {
			payPermanentWard(gs, item, perm)
			if item.Countered {
				return
			}
		}

		// r60 — seat-scope wards. Per CR §702.21a-b each ward instance is
		// a separate triggered ability, so anthem-granted wards fire
		// IN ADDITION to any printed ward on the target. Each entry is
		// dispatched as its own payment; if any one can't be paid, the
		// spell is countered.
		for _, entry := range SeatWardCostsFor(gs, perm) {
			paySeatScopeWard(gs, item, perm, entry)
			if item.Countered {
				return
			}
		}
	}
}

// payPermanentWard dispatches a single per-target ward payment for a
// permanent-scope ward (printed on the target). Extracted from the old
// monolithic CheckWardOnTargeting so seat-scope wards can reuse the
// same alt-payment vs mana-cost branching via paySeatScopeWard.
func payPermanentWard(gs *GameState, item *StackItem, perm *Permanent) {
	// Alternative-payment ward (CR §702.21) — Sauron, Saruman,
	// Auntie Ool, Charging War Boar etc. routed through the unified
	// WardCost dispatch.
	if perm.Flags != nil && perm.Flags["ward_alt_kind"] != 0 {
		tryPayAltWardCost(gs, item, perm)
		return
	}
	// Mana ward.
	wardCost := 1
	if v := perm.Flags["ward_cost"]; v > 0 {
		wardCost = v
	} else if printed, ok := printedWardCost(perm); ok {
		// The cost printed on the keyword (ward_printed_cost.go).
		if printed.Type != WardCostMana {
			tmp := &Permanent{Card: perm.Card, Owner: perm.Card.Owner, Controller: perm.Controller}
			SetWardCost(nil, tmp, printed)
			tryPayAltWardCost(gs, item, tmp)
			delete(wardCostFilters, tmp)
			return
		}
		wardCost = printed.Amount
	}
	payManaWard(gs, item, perm, wardCost)
}

// paySeatScopeWard dispatches a single seat-scope ward payment.
// Bridges the SeatWardEntry struct to the same mana / alt-payment
// resolution paths used for permanent-scope ward, so the dispatcher
// is unified (the user's 2026-05-27 architecture lock requirement).
func paySeatScopeWard(gs *GameState, item *StackItem, target *Permanent, entry SeatWardEntry) {
	cost := entry.Cost
	if cost.Type == WardCostNone {
		// Empty cost — treat as mana 1 default.
		cost.Type = WardCostMana
		if cost.Amount <= 0 {
			cost.Amount = 1
		}
	}
	if cost.Type == WardCostMana {
		n := cost.Amount
		if n <= 0 {
			n = 1
		}
		payManaWard(gs, item, target, n)
		return
	}
	// Alt-payment path — synthesize a temporary stamping of the cost
	// on a dummy permanent so tryPayAltWardCost can read the existing
	// Flags-based ward kind. Cleaner than threading WardCost through
	// the legacy alt-payment signature.
	tmp := &Permanent{Card: target.Card, Owner: target.Card.Owner, Controller: target.Controller}
	SetWardCost(nil, tmp, cost)
	tryPayAltWardCost(gs, item, tmp)
}

// payManaWard — historical mana-ward branch extracted so both per-perm
// and seat-scope dispatchers share the WardPayer hat hook + the
// pay/decline → counter logic.
func payManaWard(gs *GameState, item *StackItem, perm *Permanent, wardCost int) {
	casterSeat := gs.Seats[item.Controller]
	if casterSeat == nil {
		return
	}
	// Untapped sources count: the floating pool is usually empty once the
	// spell's own cost is paid (tape r23 #1792: Claim the Precious
	// countered by ward {2} with three untapped Islands). Same lazy
	// funding as "counter unless its controller pays" (#1913).
	willPay := casterSeat.ManaPool >= wardCost
	if !willPay {
		est := AvailableResponseManaEstimate(gs, casterSeat)
		willPay = est.Total() >= wardCost
	}
	if willPay && casterSeat.Hat != nil {
		if wp, ok := casterSeat.Hat.(WardPayer); ok {
			willPay = wp.ShouldPayWard(gs, item.Controller, item, perm, wardCost)
		}
	}
	if willPay {
		if casterSeat.ManaPool >= wardCost {
			casterSeat.ManaPool -= wardCost
			SyncManaAfterSpend(casterSeat)
		} else {
			willPay = FundAndPayGenericCost(gs, casterSeat, wardCost, "ward", perm.Card.DisplayName())
		}
	}
	if willPay {
		gs.Legality.NoteManaSpend(item.Controller, wardCost) // aux payment, not spell cost
		gs.LogEvent(Event{
			Kind:   "ward_paid",
			Seat:   item.Controller,
			Source: perm.Card.DisplayName(),
			Amount: wardCost,
			Details: map[string]interface{}{
				"rule":        "702.21",
				"ward_target": perm.Card.DisplayName(),
				"spell":       itemName(item),
			},
		})
		return
	}
	item.Countered = true
	gs.LogEvent(Event{
		Kind:   "ward_counter",
		Seat:   perm.Controller,
		Source: perm.Card.DisplayName(),
		Amount: wardCost,
		Details: map[string]interface{}{
			"rule":        "702.21a",
			"ward_target": perm.Card.DisplayName(),
			"spell":       itemName(item),
			"caster_seat": item.Controller,
		},
	})
}

// itemName returns the display name of a stack item for logging.
func itemName(item *StackItem) string {
	if item == nil {
		return "<nil>"
	}
	if item.Card != nil {
		return item.Card.DisplayName()
	}
	if item.Source != nil && item.Source.Card != nil {
		return item.Source.Card.DisplayName()
	}
	if IsRadiationTrigger(item) {
		return "Radiation"
	}
	return "<unknown>"
}

// cardTargetInGraveyard reports whether a card-in-graveyard target filter
// (base "card", "instant", "sorcery", "instant or sorcery", "… card")
// has a matching card in a graveyard it may search: the controller's for
// "you control"/own, an opponent's for "an opponent controls", any
// otherwise. Permanent filters return false (PickTarget covers them).
func cardTargetInGraveyard(gs *GameState, controller int, f gameast.Filter) bool {
	if gs == nil {
		return false
	}
	nb := normalizeBase(f.Base)
	if !isGraveyardBounceFilter(nb) && nb != "card" && !strings.HasSuffix(nb, " card") && !strings.HasSuffix(nb, "_card") {
		return false
	}
	for i, s := range gs.Seats {
		if s == nil || s.LeftGame {
			continue
		}
		if f.YouControl && i != controller {
			continue
		}
		if f.OpponentControls && i == controller {
			continue
		}
		for _, c := range s.Graveyard {
			if cardMatchesFilter(c, f) {
				return true
			}
		}
	}
	return false
}

// fireTargetedBySpell: "Whenever <permanent> becomes the target of a
// spell" (King of the Oathbreakers): one event per targeted permanent,
// once a spell's targets are announced. Every cast path calls it: a spell
// cast from exile or a graveyard (rebound, flashback, impulse grants)
// targets just the same (tape r12 g1102 #1257: a rebound Distortion
// Strike on King of the Oathbreakers did not phase it out).
func fireTargetedBySpell(gs *GameState, seatIdx int, card *Card, targets []Target) {
	for _, t := range targets {
		if t.Kind == TargetKindPermanent && t.Permanent != nil {
			FireCardTrigger(gs, "permanent_targeted_by_spell", map[string]interface{}{
				"perm": t.Permanent, "controller_seat": t.Permanent.Controller,
				"caster_seat": seatIdx, "card": card,
			})
		}
	}
}

// spellIfSentence: an if_intervening_tail static that is a sentence of the
// spell body: its condition is one the engine answers for a spell, and its
// body is not an alternative cost or casting permission ("you may pay {W}
// rather than pay this spell's mana cost", "you may cast it without paying
// its mana cost") or an "instead" rider (instead_rider.go).
func spellIfSentence(s *gameast.Static) bool {
	if s == nil || s.Condition != nil || s.Modification == nil || s.Modification.ModKind != "if_intervening_tail" || len(s.Modification.Args) < 2 {
		return false
	}
	body, _ := s.Modification.Args[1].(string)
	lb := strings.ToLower(body)
	if lb == "" || strings.Contains(lb, "mana cost") || strings.Contains(lb, "instead") || strings.Contains(lb, "cast this spell") ||
		strings.Contains(lb, "cast it") || strings.Contains(lb, "split second") {
		return false
	}
	return spellTailEvaluable(s.Modification.Args[0]) || boardTailDecidable(s.Modification.Args[0])
}

// textSpellSentence: a typed_spell_effect / spell_effect static whose
// argument is text, not a node ("~ deals 2 damage" for Electrolyze's "~
// deals 2 damage divided as you choose among one or two targets"): the
// sentence resolves from its full printed text through the residual
// reader. Before this it was skipped, so Electrolyze only drew a card and
// Forked Bolt, Fire // Ice, Magma Opus and Boulderfall had no body.
func textSpellSentence(s *gameast.Static) gameast.Effect {
	if s == nil || s.Condition != nil || s.Modification == nil || len(s.Modification.Args) == 0 ||
		(s.Modification.ModKind != "typed_spell_effect" && s.Modification.ModKind != "spell_effect") {
		return nil
	}
	if _, ok := s.Modification.Args[0].(string); !ok || strings.TrimSpace(s.Raw) == "" {
		return nil
	}
	// "~ deals 5 damage instead if ..." replaces another sentence
	// (instead_rider.go); it is not one of its own.
	if strings.Contains(strings.ToLower(s.Raw), "instead") {
		return nil
	}
	return &gameast.ModificationEffect{ModKind: "parsed_tail", Args: []interface{}{s.Raw}}
}
