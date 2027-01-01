package gameengine

import (
	"sort"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/judge"
)

// ResolveEffect is the main entry point. It dispatches on effect.Kind()
// and mutates gs in place, emitting structured events to gs.EventLog.
//
// Contract:
//   - nil effects are a no-op (the parser sometimes emits nil for
//     unstructured text; the resolver shouldn't crash on them)
//   - handlers may recurse (Sequence -> Damage + Draw)
//   - handlers never return an error; log-and-continue is the philosophy
//
// The switch uses effect.Kind() — a string — to dispatch. Go could type-
// switch on *Damage/*Draw/... but the string switch compiles to the same
// machine-code lookup table and is easier to extend when a new kind is
// added to gameast.
func ResolveEffect(gs *GameState, src *Permanent, effect gameast.Effect) {
	if gs == nil || effect == nil {
		return
	}
	switch e := effect.(type) {
	// ---- Control flow ----
	case *gameast.Sequence:
		resolveSequence(gs, src, e)
	case *gameast.Choice:
		resolveChoice(gs, src, e)
	case *gameast.Optional_:
		resolveOptional(gs, src, e) // optional_outcome.go
	case *gameast.Conditional:
		resolveConditional(gs, src, e)

	// ---- High-volume leaves first (hot path) ----
	case *gameast.Damage:
		resolveDamage(gs, src, e)
	case *gameast.Draw:
		resolveDraw(gs, src, e)
	case *gameast.Discard:
		resolveDiscard(gs, src, e)
	case *gameast.Mill:
		resolveMill(gs, src, e)
	case *gameast.GainLife:
		resolveGainLife(gs, src, e)
	case *gameast.LoseLife:
		resolveLoseLife(gs, src, e)
	case *gameast.SetLife:
		resolveSetLife(gs, src, e)

	// ---- Battlefield ops ----
	case *gameast.Destroy:
		resolveDestroy(gs, src, e)
	case *gameast.Exile:
		resolveExile(gs, src, e)
	case *gameast.Bounce:
		resolveBounce(gs, src, e)
	case *gameast.TapEffect:
		resolveTap(gs, src, e)
	case *gameast.UntapEffect:
		resolveUntap(gs, src, e)
	case *gameast.GainControl:
		resolveGainControl(gs, src, e)
	case *gameast.Sacrifice:
		resolveSacrifice(gs, src, e)
	case *gameast.TurnFaceUp:
		resolveTurnFaceUp(gs, src, e)
	case *gameast.Fight:
		resolveFight(gs, src, e)

	// ---- Tokens / buffs / counters ----
	case *gameast.CreateToken:
		// The outcome feeds "when you do" / "if you do" (Generous
		// Plunderer: "you may create a Treasure token. When you do,
		// target opponent creates a tapped Treasure token").
		before := tokensCreatedTally(gs)
		resolveCreateToken(gs, src, e)
		reportEffectOutcome(gs, tokensCreatedTally(gs) > before)
	case *gameast.Buff:
		resolveBuff(gs, src, e)
	case *gameast.GrantAbility:
		resolveGrantAbility(gs, src, e)
	case *gameast.CounterMod:
		resolveCounterMod(gs, src, e)

	// ---- Mana / library ops ----
	case *gameast.AddMana:
		resolveAddMana(gs, src, e)
	case *gameast.Tutor:
		resolveTutor(gs, src, e)
	case *gameast.Reanimate:
		resolveReanimate(gs, src, e)
	case *gameast.Recurse:
		resolveRecurse(gs, src, e)
	case *gameast.Shuffle:
		resolveShuffle(gs, src, e)

	// ---- Stack / timing ----
	case *gameast.CounterSpell:
		resolveCounterSpell(gs, src, e)
	case *gameast.CopySpell:
		resolveCopySpell(gs, src, e)
	case *gameast.CopyPermanent:
		resolveCopyPermanent(gs, src, e)
	case *gameast.ExtraTurn:
		resolveExtraTurn(gs, src, e)
	case *gameast.ExtraCombat:
		resolveExtraCombat(gs, src, e)

	// ---- Info / reveals (log-only in MVP) ----
	case *gameast.Scry:
		resolveScry(gs, src, e)
	case *gameast.Surveil:
		resolveSurveil(gs, src, e)
	case *gameast.LookAt:
		resolveLookAt(gs, src, e)
	case *gameast.Reveal:
		resolveReveal(gs, src, e)

	// ---- Win/lose ----
	case *gameast.WinGame:
		resolveWinGame(gs, src, e)
	case *gameast.LoseGame:
		resolveLoseGame(gs, src, e)

	// ---- Modification-as-effect (Wave 1a promoted labels) ----
	case *gameast.ModificationEffect:
		resolveModificationEffect(gs, src, e)

	// ---- Stubs for later phases ----
	case *gameast.Replacement:
		// §614 framework is Phase 7. Log that we saw one so later-phase
		// agents have a paper trail.
		gs.LogEvent(Event{
			Kind:   "replacement_seen",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"trigger_event": e.TriggerEvent,
			},
		})
	case *gameast.Prevent:
		// "Prevent all combat damage" (fog effects) or "prevent the next N
		// damage" to a specific source/target.
		amt, _ := evalNumber(gs, src, &e.Amount)
		isAll := (e.Amount.IsStr && e.Amount.Str == "all") || e.Duration == "until_end_of_turn"
		if amt == 0 && isAll && preventCombatToYouThisTurn(gs, src, e) {
			// "Prevent all combat damage that would be dealt to you this
			// turn" (Inkshield, Druid's Deliverance): only its caster
			// (prevent_combat_to_you.go).
		} else if amt == 0 && isAll {
			// Global fog: prevent ALL combat damage this turn. ~40 cards
			// (Fog, Moment's Peace, Clinging Mists, etc.)
			if gs.Flags == nil {
				gs.Flags = map[string]int{}
			}
			gs.Flags["prevent_all_combat_damage"] = 1
		} else if src != nil {
			if src.Flags == nil {
				src.Flags = map[string]int{}
			}
			if amt <= 0 {
				amt = 1
			}
			src.Flags["prevent_damage"] += amt
		}
		gs.LogEvent(Event{Kind: "prevent", Source: sourceName(src),
			Details: map[string]interface{}{"amount": amt, "global": isAll}})
	case *gameast.UnknownEffect:
		gs.LogEvent(Event{
			Kind:   "unknown_effect",
			Source: sourceName(src),
			Details: map[string]interface{}{
				"raw": e.RawText,
			},
		})
		// Flag the permanent so Heimdall can extract parser gaps at game end.
		if src != nil {
			if src.Flags == nil {
				src.Flags = map[string]int{}
			}
			src.Flags["parser_gap"]++
		}
		gs.LogEvent(Event{
			Kind:   "parser_gap",
			Source: sourceName(src),
			Details: map[string]interface{}{
				"snippet": e.RawText,
				"reason":  "unknown_effect",
			},
		})
	default:
		// A kind we haven't wired. Log it so the dev who added a new
		// gameast type gets an obvious signal in tests.
		gs.LogEvent(Event{
			Kind:   "unhandled_effect",
			Source: sourceName(src),
			Details: map[string]interface{}{
				"kind": effect.Kind(),
			},
		})
		// Flag the permanent so Heimdall can extract parser gaps at game end.
		if src != nil {
			if src.Flags == nil {
				src.Flags = map[string]int{}
			}
			src.Flags["parser_gap"]++
		}
		gs.LogEvent(Event{
			Kind:   "parser_gap",
			Source: sourceName(src),
			Details: map[string]interface{}{
				"snippet": effect.Kind(),
				"reason":  "unhandled_effect",
			},
		})
	}
}

// -----------------------------------------------------------------------------
// Control flow
// -----------------------------------------------------------------------------

func resolveSequence(gs *GameState, src *Permanent, e *gameast.Sequence) {
	// Resolve-time gated-rider hooks. Two independent depth counters:
	//   _max_speed_rider_depth — §702.178 (round 25)
	//   _gated_rider_depth     — Threshold + Metalcraft
	//                            + Hellbent (ability words, CR 207.2c), batched via
	//                            resolveGatedRider in keywords_gated_riders.go
	// Each fires at most once per spell resolution; nested Sequence
	// nodes increment + decrement so the rider only fires when the
	// outer call unwinds. Keeping max-speed's counter separate avoids
	// touching the round-25 wiring while still letting future rider
	// keywords slot into _gated_rider_depth.
	outer := false
	if gs != nil {
		if gs.Flags == nil {
			gs.Flags = map[string]int{}
		}
		if gs.Flags["_max_speed_rider_depth"] == 0 &&
			gs.Flags["_gated_rider_depth"] == 0 &&
			gs.Flags["_devotion_rider_depth"] == 0 {
			outer = true
		}
		gs.Flags["_max_speed_rider_depth"]++
		gs.Flags["_gated_rider_depth"]++
		gs.Flags["_devotion_rider_depth"]++
	}

	// r179 — did_prior_action success channel. Clear the producer slot
	// before each item; after the item resolves, publish whatever it
	// reported into the slot the gate reads. A did_prior_action
	// Conditional at Items[i] therefore sees exactly Items[i-1]'s
	// self-verdict, and Unknown when Items[i-1] is not wired.
	//
	// savedOutcome isolates nesting: this Sequence restores the
	// producer slot it was handed, so when THIS Sequence is itself a
	// predecessor its parent reads Unknown rather than our last child's
	// verdict. See prior_action_r179.go.
	savedOutcome, savedPrior := 0, 0
	if gs != nil {
		if gs.Flags == nil {
			gs.Flags = map[string]int{}
		}
		savedOutcome = gs.Flags[flagEffectOutcome]
		savedPrior = gs.Flags[flagPriorActionOutcome]
	}
	if gs != nil {
		gs.pronounFrames = append(gs.pronounFrames, nil)
		defer func() {
			if n := len(gs.pronounFrames); n > 0 {
				gs.pronounFrames = gs.pronounFrames[:n-1]
			}
		}()
	}
	items := foldTutorPutDestination(e.Items)
	for idx, item := range items {
		// "You may <action>. If you do, <reward>": the optional action's
		// chooser weighs the reward (optional_action.go).
		if gs != nil {
			gs.pendingOptionalReward = nil
			if _, isOpt := item.(*gameast.Optional_); isOpt && idx+1 < len(items) && isDidPriorActionGate(items[idx+1]) {
				if c, ok := items[idx+1].(*gameast.Conditional); ok {
					gs.pendingOptionalReward = c.Body
				}
			}
		}
		// "If you do, X and Y": the exporter emits the gate around X and
		// Y as the next sibling (Kalastria Highborn: "target player loses
		// 2 life and you gain 2 life"). Every corpus did_prior_action gate
		// with trailing siblings is the last sentence of its ability, so
		// a closed gate closes the rest of the Sequence too.
		gateClosed := gs != nil && isDidPriorActionGate(item) && priorActionOutcome(gs) != PriorActionSucceeded
		if gs != nil {
			gs.Flags[flagEffectOutcome] = int(PriorActionUnknown)
		}
		ResolveEffect(gs, src, item)
		if gateClosed {
			break
		}
		if gs != nil {
			// Only the NAMED set may report. Anything else publishes
			// Unknown, so an incidental report from deep inside an
			// unrelated arm can never be read as this item's verdict.
			if priorActionReportingKind(item) {
				gs.Flags[flagPriorActionOutcome] = gs.Flags[flagEffectOutcome]
			} else {
				gs.Flags[flagPriorActionOutcome] = int(PriorActionUnknown)
			}
		}
	}
	if gs != nil {
		gs.Flags[flagEffectOutcome] = savedOutcome
		gs.Flags[flagPriorActionOutcome] = savedPrior
	}

	if gs != nil {
		gs.Flags["_max_speed_rider_depth"]--
		gs.Flags["_gated_rider_depth"]--
		gs.Flags["_devotion_rider_depth"]--
		if outer {
			// Keep the rider-depth counters POSITIVE while we invoke
			// the riders. ApplyThresholdRider / ApplyMetalcraftRider /
			// etc. call ResolveEffect on a Sequence rider body; that
			// nested resolveSequence must NOT see depth==0 and treat
			// itself as the outer call (which would re-fire the same
			// riders against the same src and recurse forever — Loki
			// r36 caught this as a stack overflow on threshold cards).
			gs.Flags["_max_speed_rider_depth"]++
			gs.Flags["_gated_rider_depth"]++
			gs.Flags["_devotion_rider_depth"]++
			ApplyMaxSpeedRider(gs, src)
			resolveGatedRider(gs, src)
			ApplyDevotionRidersAllColors(gs, src)
			gs.Flags["_max_speed_rider_depth"]--
			gs.Flags["_gated_rider_depth"]--
			gs.Flags["_devotion_rider_depth"]--
		}
	}
}

func resolveChoice(gs *GameState, src *Permanent, e *gameast.Choice) {
	if len(e.Options) == 0 {
		return
	}
	// Modes chosen as the spell was cast (choice_cast_modes.go).
	if chosen, counterTarget, ok := lockedChoiceModes(gs, e); ok {
		resolveLockedChoice(gs, src, e, chosen, counterTarget)
		return
	}
	// "{T}: Add {G}, {W}, or {U}." (Noble Hierarch, Talisman-style
	// choices on creatures): add the colour the controller still needs.
	if resolveManaColorChoice(gs, src, e) {
		return
	}
	// "Choose one or more" with no cast-time choice (a triggered ability):
	// the controller picks how many (mode_set_choice.go).
	if e.OrMore {
		resolveOrMoreChoice(gs, src, e)
		return
	}
	pick, _ := evalNumber(gs, src, &e.Pick)
	if pick < 1 {
		pick = 1
	}
	if pick > len(e.Options) {
		pick = len(e.Options)
	}

	// Delegate mode selection to Hat if available (§601.2c).
	//
	// R60 round 5 — for pick > 1 (Cryptic Command, Charms, Mardu Charm,
	// commands and other multi-mode spells) the pre-fix path called
	// ChooseMode ONCE and resolved ONE mode, regardless of `pick`. The
	// "fallback: first N in order" path below was the only thing
	// honoring pick > 1, and it only fired when no Hat was present. So
	// every multi-mode spell cast by an AI-driven seat under-resolved.
	//
	// Fix: loop ChooseMode `pick` times. Between calls, remove the
	// chosen mode from the slice the hat sees so it can't re-pick the
	// same option (the hat may also use its own follow-up-pick detection
	// to bias toward synergistic complements — see yggdrasil
	// ChooseMode's same-source diversity logic). Resolve all chosen
	// effects in PRINTED ORDER per CR §608.2g — modes resolve in the
	// order they appear on the card, NOT the order they were chosen.
	seatIdx := 0
	if src != nil {
		seatIdx = src.Controller
	}
	if seatIdx >= 0 && seatIdx < len(gs.Seats) && gs.Seats[seatIdx] != nil && gs.Seats[seatIdx].Hat != nil {
		hat := gs.Seats[seatIdx].Hat

		// Working slices: `remaining` is what we present to ChooseMode;
		// `remainingIdx` maps each entry back to its original position
		// in e.Options so we can resolve in printed order at the end.
		remaining := make([]gameast.Effect, len(e.Options))
		copy(remaining, e.Options)
		remainingIdx := make([]int, len(e.Options))
		for i := range remainingIdx {
			remainingIdx[i] = i
		}

		chosenOriginalIdx := make([]int, 0, pick)
		for picks := 0; picks < pick && len(remaining) > 0; picks++ {
			localPick := hat.ChooseMode(gs, seatIdx, remaining)
			if localPick < 0 || localPick >= len(remaining) {
				break
			}
			chosenOriginalIdx = append(chosenOriginalIdx, remainingIdx[localPick])
			// Remove the picked entry from both slices to prevent
			// duplicate-mode picks on subsequent iterations.
			remaining = append(remaining[:localPick], remaining[localPick+1:]...)
			remainingIdx = append(remainingIdx[:localPick], remainingIdx[localPick+1:]...)
		}

		if len(chosenOriginalIdx) > 0 {
			// Resolve in printed order per CR §608.2g.
			sort.Ints(chosenOriginalIdx)
			for _, idx := range chosenOriginalIdx {
				resolveModeOption(gs, src, e.Options[idx])
			}
			return
		}
	}

	// Fallback: resolve the first N options in order.
	for i := 0; i < pick; i++ {
		resolveModeOption(gs, src, e.Options[i])
	}
}

func resolveConditional(gs *GameState, src *Permanent, e *gameast.Conditional) {
	// CR §701.61 — "you may forage. If you do, X" parses to a Conditional
	// gated on paid_optional_cost(forage). evalCondition can't pay a cost
	// (it is side-effect-free and shared with legality / intervening-if
	// checks), so the optional payment + branch live here in the
	// resolution path. resolvePaidOptionalCost returns handled=false for
	// any other optional-cost kind, leaving the historical fail-closed
	// behavior untouched.
	if e.Condition != nil && e.Condition.Kind == "paid_optional_cost" {
		// "you may pay {1}{G} if this permanent is attached to a creature
		// you control. If you do, ... that creature" (Springheart
		// Nantuko; paid_cost_attached.go).
		cond, body, attachedOK := splitPaidCostAttachedClause(gs, src, e.Condition, e.Body)
		if !attachedOK {
			if e.ElseBody != nil {
				ResolveEffect(gs, src, e.ElseBody)
			} else {
				reportEffectOutcome(gs, false)
			}
			return
		}
		if handled, took := resolvePaidOptionalCost(gs, src, cond); handled {
			if took {
				if body != nil {
					ResolveEffect(gs, src, body)
				}
			} else if e.ElseBody != nil {
				ResolveEffect(gs, src, e.ElseBody)
			}
			return
		}
	}
	// r179 — "for each X, <body>" is an iteration count, not a gate, so a
	// boolean evalCondition case cannot express it; the arm lives here for
	// the same reason paid_optional_cost does. It fails closed: a set it
	// cannot count or a body that needs a per-element binding returns
	// false and keeps hitting the condition census under "for_each".
	// See for_each_iteration_r179.go and FOREACH_CENSUS.md.
	if e.Condition != nil && e.Condition.Kind == "for_each" {
		if resolveForEach(gs, src, e) {
			return
		}
	}
	if evalCondition(gs, src, e.Condition) {
		if e.Body != nil {
			ResolveEffect(gs, src, e.Body)
		}
	} else if e.ElseBody != nil {
		ResolveEffect(gs, src, e.ElseBody)
	} else {
		// A gated action whose gate failed did not happen: a following
		// "if you do" reads false (prior_action_r179.go; Riders of the
		// Mark's "if this creature attacked this turn, return it ... If
		// you do, create ..."). When the gate holds, the body reports.
		reportEffectOutcome(gs, false)
	}
}

// resolvePaidOptionalCost attempts to pay an optional cost named by a
// paid_optional_cost condition (CR §601.2b "may"). It returns
// handled=true only for cost kinds it knows how to pay; took reports
// whether the optional cost was actually paid (gating the "if you do"
// body). For an unrecognized cost it returns handled=false so the caller
// falls back to the default condition evaluation.
//
// Currently wires "forage" (CR §701.61). The cost is optional and its
// gated effect is always upside, so the simulation forages whenever it is
// able — refining this into a Hat-driven "should I forage?" decision is a
// follow-up.
func resolvePaidOptionalCost(gs *GameState, src *Permanent, c *gameast.Condition) (handled, took bool) {
	if c == nil || len(c.Args) == 0 {
		return false, false
	}
	name, _ := c.Args[0].(string)
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "forage":
		if src == nil {
			return true, false
		}
		return true, Forage(gs, src.Controller, sourceName(src))
	}
	// r178 — the resource costs (mana, energy, life, discard, loot).
	// Forage above is 2 of the corpus's 717 nodes; everything else used
	// to fall straight through to the fail-closed default. See
	// paid_optional_cost_r178.go.
	return payOptionalCost(gs, src, name)
}

// evalCondition evaluates a boolean condition. MVP supports the common
// kinds the parser emits today. Unrecognized kinds FAIL CLOSED (return
// false) and emit a "condition_unrecognized" event: a condition is a
// gate (intervening-if, as-long-as), and treating an unevaluable gate
// as satisfied silently grants effects that should not happen — wrong
// behavior that gameplay audits can't see. A false gate is a visible
// no-op ("card did nothing") that telemetry can burn down by kind.
// The "raw" kind (parser recognized a conditional but couldn't
// decompose the text) deliberately keeps the historical default-true;
// flipping it is a separate, larger-blast-radius decision.
func evalCondition(gs *GameState, src *Permanent, c *gameast.Condition) bool {
	if c == nil {
		return true
	}
	// r178 — a raw-text gate ("if", "etb_if") carries an undecomposed
	// oracle clause instead of structured args. Re-parse it through the
	// grammar parseConditionText already speaks. A clause that does not
	// map to something we can answer honestly returns nil and falls
	// through to the fail-closed default below, still counted under its
	// original kind. See condition_if_reparse_r178.go.
	if rawConditionKinds[c.Kind] && len(c.Args) > 0 {
		// "if its toughness was less than 1" on a death trigger reads the
		// creature that died (Massacre Girl, Known Killer).
		if txt, ok := c.Args[0].(string); ok {
			if ok, holds := evalDiedObjectToughness(strings.ToLower(strings.TrimSpace(txt)), resolvingTriggerEventObject(gs)); ok {
				return holds
			}
			// Formidable and friends: "if creatures you control have
			// total power N or greater" (tape r8 g706: Surrak, the Hunt
			// Caller logged condition_unrecognized and granted nothing).
			// "if it's not their turn" / "if it isn't that player's turn"
			// (Glademuse, Scytheclaw Raptor): the trigger's event player
			// (the caster) is not the active player.
			// "if you control another Wolf or Werewolf"; "if it has three
			// or more +1/+1 counters on it" (condition_text_or_counters.go).
			low := strings.ToLower(strings.TrimSpace(txt))
			if holds, ok := evalOrControlCondition(gs, src, low); ok {
				return holds
			}
			if holds, ok := evalCountersOnCondition(src, low); ok {
				return holds
			}
			if negated, ok := theirTurnCondition(txt); ok {
				if seat, ok := thatPlayerEventSeat(gs); ok {
					return (seat == gs.Active) != negated
				}
			}
			if m := totalPowerRE.FindStringSubmatch(strings.ToLower(txt)); m != nil && src != nil &&
				src.Controller >= 0 && src.Controller < len(gs.Seats) && gs.Seats[src.Controller] != nil {
				n, _ := strconv.Atoi(m[1])
				return totalPowerControlled(gs, src.Controller) >= n
			}
		}
	}
	if rawConditionKinds[c.Kind] {
		if inner := reparseRawCondition(c); inner != nil {
			return evalCondition(gs, src, inner)
		}
	}
	switch c.Kind {
	case "life_threshold":
		// args = (op, n). MVP: check source controller's life.
		if src == nil || len(c.Args) < 2 {
			return true
		}
		if src.Controller < 0 || src.Controller >= len(gs.Seats) {
			return true
		}
		op, _ := c.Args[0].(string)
		n, _ := asInt(c.Args[1])
		life := gs.Seats[src.Controller].Life
		return compareInt(life, op, n)
	case compareOpponentCondKind:
		return evalCompareOpponent(gs, src, c)
	case "you_control":
		if color, ok := coloredPermanentCondition(c); ok {
			return controlsColoredPermanent(gs, controllerSeat(src), color)
		}
		if src == nil {
			return false
		}
		filter := ""
		if len(c.Args) > 0 {
			filter, _ = c.Args[0].(string)
		}
		if filter == "" {
			return len(gs.Seats[src.Controller].Battlefield) > 0
		}
		return countControlledByType(gs, src.Controller, filter) > 0

	case "you_dont_control":
		if src == nil {
			return true
		}
		filter := ""
		if len(c.Args) > 0 {
			filter, _ = c.Args[0].(string)
		}
		if filter == "" {
			return len(gs.Seats[src.Controller].Battlefield) == 0
		}
		return countControlledByType(gs, src.Controller, filter) == 0

	case "card_count_zone":
		if len(c.Args) < 3 {
			return true
		}
		zone, _ := c.Args[0].(string)
		op, _ := c.Args[1].(string)
		n, _ := asInt(c.Args[2])
		if len(c.Args) > 3 {
			// A qualified count (graveyard_count_gate.go).
			q, _ := c.Args[3].(string)
			return compareInt(countQualifiedGraveyard(gs, src, q), op, n)
		}
		count := countCardsInZone(gs, src, zone, "you")
		return compareInt(count, op, n)

	case "you_attacked_this_turn":
		if src == nil {
			return false
		}
		return CheckRaid(gs, src.Controller)

	case "combat_damage_by_subtype":
		// Turn.CombatDamageBy lists, per controller, the cards that dealt
		// combat damage to a player this turn.
		sub := ""
		if len(c.Args) > 0 {
			sub, _ = c.Args[0].(string)
		}
		if gs == nil || sub == "" {
			return false
		}
		for _, s := range gs.Seats {
			if s == nil {
				continue
			}
			for _, card := range s.Turn.CombatDamageBy {
				if cardHasSubtype(card, sub) {
					return true
				}
			}
		}
		return false

	case "self_attacked_this_turn":
		return AttackedThisTurn(gs, src)

	case "kicked", "was_kicked":
		// Kicker is tracked as a flag on the permanent. Thor emits both
		// spellings; r178 aliases them rather than leaving one failing closed.
		if src == nil {
			return false
		}
		kickCount := src.Flags["kicked"]
		if kickCount == 0 {
			// A resolving instant or sorcery is a synthetic permanent with
			// no flags; its kick lives on the StackItem's CostMeta.
			if item := currentResolvingSpell(gs, src); item != nil && item.CostMeta != nil {
				if n, ok := item.CostMeta["multikick_count"].(int); ok && n > 0 {
					kickCount = n
				} else if k, _ := item.CostMeta["kicked"].(bool); k {
					kickCount = 1
				}
			}
		}
		needed := 1
		if len(c.Args) > 0 {
			needed, _ = asInt(c.Args[0])
		}
		return kickCount >= needed

	case "hellbent":
		// CR §702.45 — controller has no cards in hand. Routes through
		// the card-facing HellbentActive predicate so the gating logic
		// stays single-sourced for both parsed AST conditionals and
		// direct per_card handlers.
		if src == nil {
			return false
		}
		return HellbentActive(gs, src.Controller)

	case "coven":
		// CR §702.152a — controller has three or more creatures with
		// different powers. Routes through the live CovenActive predicate
		// (current Permanent.Power(), deduped by power value) so the gate
		// re-evaluates dynamically as the board changes (a creature
		// entering/leaving, a +1/+1 counter, an anthem flips it) rather
		// than reading a stale snapshot. Without this case, a coven
		// intervening-if / conditional / static gate fell through to the
		// fail-closed default and the ability NEVER fired even at coven.
		if src == nil {
			return false
		}
		return CovenActive(gs, src.Controller)

	case "descended_this_turn", "you_descended_this_turn":
		if src == nil {
			return false
		}
		desc := gs.Flags["descended_"+strconv.Itoa(src.Controller)]
		return desc > 0

	case "opponent_discarded_this_turn":
		if src == nil {
			return false
		}
		for i := range gs.Seats {
			if i == src.Controller {
				continue
			}
			key := "discarded_" + strconv.Itoa(i)
			if d, ok := gs.Flags[key]; ok && d > 0 {
				return true
			}
		}
		return false

	case "first_combat_phase":
		if gs.Flags == nil {
			return true
		}
		combats := gs.Flags["combat_phases_this_turn"]
		return combats <= 1

	case "not_your_turn":
		if src == nil {
			return true
		}
		return gs.Active != src.Controller

	case "your_turn":
		if src == nil {
			return false
		}
		return gs.Active == src.Controller

	case "counter_on_self":
		if src == nil || len(c.Args) < 3 {
			return true
		}
		kind, _ := c.Args[0].(string)
		op, _ := c.Args[1].(string)
		n, _ := asInt(c.Args[2])
		count := 0
		if src.Counters != nil {
			count = src.Counters[kind]
		}
		return compareInt(count, op, n)

	case "self_is_type":
		if src == nil || len(c.Args) < 1 {
			return true
		}
		typeName, _ := c.Args[0].(string)
		return src.hasType(typeName) || (src.Card != nil && cardHasType(src.Card, typeName))

	case "permanent_left_this_turn":
		if gs.Flags == nil {
			return false
		}
		key := "permanent_left_bf"
		if src != nil {
			key = "permanent_left_bf_" + strconv.Itoa(src.Controller)
		}
		left := gs.Flags[key]
		return left > 0

	case "mana_spent":
		// MVP: default true (mana tracking not fully implemented)
		return true

	case colorsSpentCondKind:
		// #1260 — "if {R}{R} was spent to cast it".
		return evalColorsSpent(gs, src, c)

	case "self_was_cast":
		// CR §603.6c — true iff the source permanent entered via the cast
		// pipeline (resolvePermanentSpellETB sets the flag). Args[0] is a
		// bool: when true, also require cast_from_hand (Cyclone Summoner,
		// Breaching Leviathan, Wild Pair).
		if src == nil || src.Flags == nil {
			return false
		}
		if src.Flags["was_cast"] == 0 {
			return false
		}
		if len(c.Args) > 0 {
			if fromHand, _ := c.Args[0].(bool); fromHand {
				return src.Flags["cast_from_hand"] >= 1
			}
		}
		return true

	case "self_was_not_cast":
		// Inverse of self_was_cast — Preston the Vanisher, etc.
		if src == nil || src.Flags == nil {
			return true
		}
		return src.Flags["was_cast"] == 0

	case "you_control_count":
		// r178 — args = (filter, op, n). The quantified form of
		// you_control ("you control three or more artifacts"). Before
		// r178 the quantifier stayed glued to the filter and
		// countControlledByType matched nothing, so every one of these
		// read a confident zero.
		if src == nil || len(c.Args) < 3 {
			return false
		}
		filter, _ := c.Args[0].(string)
		op, _ := c.Args[1].(string)
		n, _ := asInt(c.Args[2])
		return compareInt(countControlledByType(gs, src.Controller, filter), op, n)

	case "you_control_creature_power_ge":
		// args = (n). Live census on .206 read 26,411 fail-closed
		// evaluations of this kind — it is emitted directly by Thor,
		// not only via the raw-text path.
		if src == nil || len(c.Args) < 1 {
			return false
		}
		n, _ := asInt(c.Args[0])
		for _, p := range gs.Seats[src.Controller].Battlefield {
			if p == nil || !p.hasType("creature") {
				continue
			}
			if p.Power() >= n {
				return true
			}
		}
		return false

	case "self_is_tapped":
		if src == nil {
			return false
		}
		return src.Tapped

	case "self_is_untapped":
		if src == nil {
			return false
		}
		return !src.Tapped

	case "self_has_counter":
		// args = (kind). "if it has a +1/+1 counter on it" — the
		// one-or-more form of counter_on_self.
		if src == nil || len(c.Args) < 1 {
			return false
		}
		kind, _ := c.Args[0].(string)
		if src.Counters == nil {
			return false
		}
		return src.Counters[kind] > 0

	case "creature_died_this_turn", "morbid":
		// Morbid: "if a creature died this turn" — any creature, any
		// seat, during the current game turn. gs.TurnDeaths is bumped by
		// zone_change.go on both death paths and reset at turn start.
		return gs != nil && gs.TurnDeaths > 0

	case "fateful_hour":
		// Fateful hour — controller at 5 or less life.
		if src == nil || src.Controller < 0 || src.Controller >= len(gs.Seats) {
			return false
		}
		return gs.Seats[src.Controller].Life <= 5

	case "you_are_monarch":
		if src == nil {
			return false
		}
		return IsMonarch(gs, src.Controller)

	case "opponent_is_monarch":
		// Queen Marchesa: "if an opponent is the monarch".
		if src == nil || gs.Flags == nil || gs.Flags["has_monarch"] != 1 {
			return false
		}
		return gs.Flags["monarch_seat"] != src.Controller

	case "you_control_commander", "lieutenant":
		// Lieutenant — "as long as you control your commander".
		if src == nil || src.Controller < 0 || src.Controller >= len(gs.Seats) {
			return false
		}
		return ControlsCommander(gs, src.Controller)

	// r178 — ability-word gates. Every predicate below already existed,
	// exported, with its own tests; evalCondition simply never called
	// any of them, so a threshold / delirium / metalcraft / spell
	// mastery / ferocious / raid gate in CONDITION position fell to the
	// fail-closed default while the card's rider-position gate worked
	// fine. 201 nodes across 201 cards in the 2026-10-16 dataset.
	//
	// Deliberately NOT wired, because the AST does not carry enough to
	// answer them and a guess would be worse than a counted no-op:
	//   domain (21 nodes)            — a COUNT with no threshold in args
	//   landfall (5)                 — no per-seat land-entered flag
	// Each stays on the census burn-down list.
	// #1379 — werewolf transform gates, answered from the previous
	// turn's spell record (ResetTurnTallies). "No spells were cast last
	// turn" counts every player; "a player cast two or more spells last
	// turn" asks whether any single player did.
	case "no_spells_cast_last_turn":
		return gs != nil && gs.LastTurnSpells.HasLastTurn && gs.LastTurnSpells.Total == 0
	case "two_plus_spells_cast_last_turn":
		return gs != nil && gs.LastTurnSpells.MaxBySeat >= 2

	case "threshold":
		if src == nil {
			return false
		}
		return ThresholdActive(gs, src.Controller)

	case "delirium":
		if src == nil {
			return false
		}
		return DeliriumActive(gs, src.Controller)

	case "metalcraft":
		if src == nil {
			return false
		}
		return MetalcraftActive(gs, src.Controller)

	case "spell_mastery":
		if src == nil {
			return false
		}
		return SpellMasteryActive(gs, src.Controller)

	case "ferocious":
		if src == nil {
			return false
		}
		return FerociousActive(gs, src.Controller)

	case "raid":
		if src == nil {
			return false
		}
		return RaidActive(gs, src.Controller)

	case "gained_life_this_turn":
		if src == nil || src.Controller < 0 || src.Controller >= len(gs.Seats) {
			return false
		}
		return gs.Seats[src.Controller].Turn.LifeGained > 0

	case "self_had_counter":
		// "If it had a <kind> counter on it": the source as it left.
		kind := ""
		if len(c.Args) > 0 {
			kind, _ = c.Args[0].(string)
		}
		return src != nil && kind != "" && src.Counters[kind] > 0

	case "self_had_no_counters":
		if src == nil {
			return false
		}
		for _, n := range src.Counters {
			if n > 0 {
				return false
			}
		}
		return true

	case "it_was_a_creature":
		// A dies/leaves gate — "it" is the source, past tense. A permanent
		// that had stopped being a creature (a returned Enduring
		// enchantment, a bestowed Aura) was not one.
		if src == nil || permSuppressesCreatureType(src) {
			return false
		}
		return src.hasType("creature") || (src.Card != nil && cardHasType(src.Card, "creature"))

	case "no_creatures_on_battlefield":
		// Board-wide, not per-seat: "if there are no creatures on the
		// battlefield" counts every seat.
		for i := range gs.Seats {
			if gs.Seats[i] == nil {
				continue
			}
			for _, p := range gs.Seats[i].Battlefield {
				if p != nil && p.hasType("creature") {
					return false
				}
			}
		}
		return true

	case "did_prior_action":
		// r179 — "if you do" / "if you did" / "if that creature died
		// this way": a gate on whether the PRECEDING Sequence item
		// actually happened. All 191 corpus nodes are direct Sequence
		// children at index >= 1, so resolveSequence has published the
		// predecessor's self-verdict before we get here.
		//
		// THREE states. Succeeded/Failed answer the gate. Unknown — an
		// unwired or unreportable predecessor — deliberately BREAKS out
		// to the fail-closed default below and still bumps the census,
		// so the remaining gap stays measurable instead of becoming a
		// silent wrong answer. See prior_action_r179.go.
		switch priorActionOutcome(gs) {
		case PriorActionSucceeded:
			return true
		case PriorActionFailed:
			return false
		}
		// Unknown — fall through to the census + fail-closed default.

	case "raw":
		// Parser-recognized conditional whose text couldn't be
		// decomposed — retains default-true (see doc comment above).
		return true
	}
	// Fail closed: an unrecognized condition kind must not silently
	// satisfy its gate. Log the kind so the unhandled set is a
	// measurable burn-down list instead of invisible wrongness.
	//
	// r176 — the census comes FIRST and is unconditional on gs. The
	// LogEvent below writes into gs.EventLog, which the grinder
	// discards (EventLogNone), so for five rounds the burn-down list
	// promised by the comment above has read zero on the only box that
	// runs enough games to populate it. The counter is process-global
	// and survives into the grinder's periodic line.
	if gs != nil && gs.Flags != nil && gs.Flags[condProbeFlag] > 0 {
		// A trigger-time probe (intervening_if_probe.go): not an answer,
		// and resolution will evaluate (and count) it for real.
		gs.Flags[condProbeUnknownFlag] = 1
		return false
	}
	bumpConditionUnrecognized(c.Kind)
	if gs != nil {
		gs.LogEvent(Event{
			Kind:   "condition_unrecognized",
			Seat:   controllerSeat(src),
			Target: -1,
			Source: sourceName(src),
			Details: map[string]interface{}{
				"condition_kind": c.Kind,
			},
		})
	}
	return false
}

// compareInt is the complete set of standard int comparison operators.
// "!=" is currently unreachable from any Go-side emitter (parser
// produces "<=" / ">=" / "==" / "<" / ">" for Condition args + Filter
// ManaValueOp), but the symmetry with "==" makes it forward-compat
// for any future "not equal" oracle pattern. Phase 1D-residue audit
// flagged the arm; kept because the alternative default (return false)
// would silently return "values are equal" for genuinely-unequal
// inputs if the parser ever emits "!=".
func compareInt(a int, op string, b int) bool {
	switch op {
	case "<":
		return a < b
	case "<=":
		return a <= b
	case ">":
		return a > b
	case ">=":
		return a >= b
	case "==", "=":
		return a == b
	case "!=":
		return a != b
	}
	return false
}

// countControlledByType counts permanents a player controls matching a type filter.
var colorNames = map[string]string{
	"white": "W", "blue": "U", "black": "B", "red": "R", "green": "G",
}

func countControlledByType(gs *GameState, seat int, filter string) int {
	if gs == nil || seat < 0 || seat >= len(gs.Seats) {
		return 0
	}
	filter = strings.ToLower(strings.TrimSpace(filter))
	count := 0
	// Extract color prefix if present (e.g. "green permanent" → color="G", remainder="permanent").
	var requireColor string
	for cName, cCode := range colorNames {
		if strings.HasPrefix(filter, cName+" ") {
			requireColor = cCode
			filter = strings.TrimSpace(filter[len(cName)+1:])
			break
		}
	}
	// Strip trailing junk after comma (parser artifact).
	if idx := strings.Index(filter, ","); idx > 0 {
		filter = strings.TrimSpace(filter[:idx])
	}
	// Extract "with power N or greater" suffix.
	minPower := -1
	if idx := strings.Index(filter, " with power "); idx > 0 {
		rest := filter[idx+12:]
		filter = strings.TrimSpace(filter[:idx])
		n, _ := strconv.Atoi(strings.Fields(rest)[0])
		if n > 0 {
			minPower = n
		}
	}
	// "creature with flying": a keyword the permanent has now.
	requireKw := ""
	if idx := strings.Index(filter, " with "); idx > 0 && grantableKeywords[strings.TrimSpace(filter[idx+6:])] {
		requireKw = strings.TrimSpace(filter[idx+6:])
		filter = strings.TrimSpace(filter[:idx])
	}
	for _, p := range gs.Seats[seat].Battlefield {
		if p == nil || p.Card == nil {
			continue
		}
		if requireKw != "" && !gs.HasKeywordOf(p, requireKw) {
			continue
		}
		if requireColor != "" {
			hasColor := false
			for _, c := range p.Card.Colors {
				if c == requireColor {
					hasColor = true
					break
				}
			}
			if !hasColor {
				continue
			}
		}
		if filter == "" || filter == "permanent" || matchesControlFilter(p, filter) {
			if minPower >= 0 && p.Card.BasePower < minPower {
				continue
			}
			count++
		}
	}
	return count
}

// -----------------------------------------------------------------------------
// Leaf handlers
// -----------------------------------------------------------------------------

func resolveDamage(gs *GameState, src *Permanent, e *gameast.Damage) {
	amount, _ := evalNumber(gs, src, &e.Amount)
	if e.FromReferent {
		// "That creature deals damage equal to its power to each other
		// creature" (Too Greedily, Too Deep): the creature the previous
		// effect acted on is the source of the damage (#1290).
		if p := chainReferentPermanent(gs); p != nil {
			src = p
		}
	}
	if amount <= 0 {
		return
	}
	// A bound event player who has left the game is not a different
	// opponent. Do not let legacy untargeted fallbacks redirect damage.
	if boundThatPlayerGone(gs, e.Target) {
		return
	}
	var targets []Target
	if t, ok := thatSpellsControllerTarget(gs, e); ok {
		targets = []Target{t} // Mindswipe (counter_unless_riders.go)
	} else {
		targets = PickTargetHarmful(gs, src, e.Target)
	}
	// A REQUIRED "target X" damage effect with no legal target fizzles at the
	// §608.2b resolution gate (stack.go ResolveStackTop) before reaching here,
	// so it never manufactures a target. Untargeted damage shapes that found
	// no seat fall through to the legacy opponent default (unchanged behavior).
	if len(targets) == 0 && src != nil && !e.Target.Targeted {
		opps := gs.Opponents(src.Controller)
		if len(opps) > 0 {
			targets = []Target{{Kind: TargetKindSeat, Seat: opps[0]}}
		}
	}
	if e.Divided && len(targets) > 1 {
		// CR §601.2d: "distribute N damage among any number of targets".
		// The caster divides the total damage among the targets at cast
		// time. MVP heuristic: distribute as evenly as possible, with
		// remainder going to the first target(s). A Hat-driven chooser
		// can override this via ChooseDamageDistribution in the future.
		distributeDamage(gs, src, targets, amount)
	} else {
		dealt := 0
		for _, t := range targets {
			dealt += dealDamageWithKeywords(gs, src, t, amount)
		}
		// #1290 — "you gain life equal to the damage dealt this way" /
		// "… and you gain that much life".
		chainAddDamage(gs, dealt)
		chainSetAmount(gs, dealt)
	}
}

// distributeDamage divides `total` damage among `targets` as evenly as
// possible. CR §601.2d requires each target to receive at least 1 damage
// when damage is being distributed. Remainder after equal division goes
// to the first targets (heuristic: prioritize player targets over
// permanent targets since reducing life totals is typically more
// impactful for game outcome).
func distributeDamage(gs *GameState, src *Permanent, targets []Target, total int) {
	n := len(targets)
	if n == 0 || total <= 0 {
		return
	}
	// CR §601.2d: each chosen target must receive at least 1 damage.
	// If total < number of targets, only assign to the first `total` targets.
	if total < n {
		for i := 0; i < total; i++ {
			dealDamageWithKeywords(gs, src, targets[i], 1)
		}
		gs.LogEvent(Event{
			Kind:   "damage_distributed",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Amount: total,
			Details: map[string]interface{}{
				"targets_hit":   total,
				"targets_total": n,
				"rule":          "601.2d",
			},
		})
		return
	}
	base := total / n
	remainder := total % n
	// Hat-driven distribution: ask the controller's Hat if it implements
	// the optional DamageDistributor interface.
	controller := controllerSeat(src)
	if controller >= 0 && controller < len(gs.Seats) {
		seat := gs.Seats[controller]
		if seat != nil && seat.Hat != nil {
			if dd, ok := seat.Hat.(DamageDistributor); ok {
				amounts := dd.ChooseDamageDistribution(gs, controller, targets, total)
				if len(amounts) == n {
					// Validate: sum must equal total, each >= 1.
					sum := 0
					valid := true
					for _, a := range amounts {
						if a < 1 {
							valid = false
							break
						}
						sum += a
					}
					if valid && sum == total {
						for i, t := range targets {
							dealDamageWithKeywords(gs, src, t, amounts[i])
						}
						gs.LogEvent(Event{
							Kind:   "damage_distributed",
							Seat:   controller,
							Source: sourceName(src),
							Amount: total,
							Details: map[string]interface{}{
								"distribution": amounts,
								"rule":         "601.2d",
							},
						})
						return
					}
				}
			}
		}
	}
	// Default heuristic: even split with remainder to first targets.
	for i, t := range targets {
		dmg := base
		if i < remainder {
			dmg++
		}
		dealDamageWithKeywords(gs, src, t, dmg)
	}
	gs.LogEvent(Event{
		Kind:   "damage_distributed",
		Seat:   controllerSeat(src),
		Source: sourceName(src),
		Amount: total,
		Details: map[string]interface{}{
			"targets": n,
			"base":    base,
			"rule":    "601.2d",
		},
	})
}

// applyDamage applies damage after replacement and prevention, and
// returns the amount ACTUALLY dealt — 0 when the damage was prevented,
// replaced to nothing, or cancelled.
//
// The return value exists because callers that key a rider off damage
// (lifelink, deathtouch) must use what landed, not what was intended.
// Combat already does this: it computes `amount` post-prevention itself
// and gates `deathtouch_damaged` on `amount > 0` (combat.go). The fight
// path had no way to know, so it keyed both riders off the attacker's
// POWER and over-gained life whenever fight damage was prevented, while
// still marking a target deathtouched that was never actually damaged.
//
// The named return means every existing early return (cancelled,
// prevented, zero-after-replacement) yields 0 without further edits, and
// adding a result is source-compatible with the ten existing callers that
// invoke this as a statement.
func applyDamage(gs *GameState, src *Permanent, t Target, amount int) (dealt int) {
	switch t.Kind {
	case TargetKindSeat:
		if t.Seat < 0 || t.Seat >= len(gs.Seats) {
			return
		}
		// §614: fire would_be_dealt_damage replacement chain. Build the
		// event in-place so we can re-read mutated target fields after
		// FireEvent — redirect handlers (Stuffy Doll, Maze of Ith) rewrite
		// ev.TargetSeat / ev.TargetPerm.
		ev := NewReplEvent("would_be_dealt_damage")
		ev.Source = src
		ev.TargetSeat = t.Seat
		ev.SetCount(amount)
		FireEvent(gs, ev)
		if ev.Cancelled || ev.Count() <= 0 {
			return
		}
		// §614 redirection: if the chain rerouted the damage, recurse with
		// the new target so prevention (§615) applies to the redirected
		// target, not the original.
		if ev.TargetPerm != nil {
			applyDamage(gs, src, Target{Kind: TargetKindPermanent, Permanent: ev.TargetPerm}, ev.Count())
			return
		}
		if ev.TargetSeat != t.Seat {
			applyDamage(gs, src, Target{Kind: TargetKindSeat, Seat: ev.TargetSeat}, ev.Count())
			return
		}
		modified := ev.Count()
		// §614 damage replacement — doublers (Furnace of Rath, Gratuitous
		// Violence) and +N effects (Torbran) registered in the
		// DamageReplacements registry must apply to SPELL/ability damage too,
		// not just combat. Pre-r63 applyDamage consulted only the ReplEvent
		// redirect chain above, so a Furnace failed to double a burn spell.
		// Runs BEFORE the §615 prevention shields per §616.
		if len(gs.DamageReplacements) > 0 {
			ctx := &DamageContext{
				Source:     src,
				SourceName: sourceName(src),
				TargetSeat: t.Seat,
				Kind:       DamageNonCombatPlayer,
				Amount:     modified,
			}
			ApplyDamageReplacement(gs, ctx)
			if ctx.Prevented || ctx.Amount <= 0 {
				return
			}
			modified = ctx.Amount
		}
		// §615: apply prevention shields before dealing damage.
		modified = PreventDamageToPlayer(gs, t.Seat, modified, src)
		if modified <= 0 {
			return
		}
		gs.Seats[t.Seat].Life -= modified
		dealt = modified
		// Track turn counters for noncombat damage / life loss.
		gs.Seats[t.Seat].Turn.LifeLost += modified
		gs.Seats[t.Seat].Turn.DamageReceived += modified
		// Set damage_taken_this_turn flag so Bloodthirst (§702.54) and
		// similar mechanics can detect non-combat damage to this player.
		if gs.Seats[t.Seat].Flags == nil {
			gs.Seats[t.Seat].Flags = map[string]int{}
		}
		gs.Seats[t.Seat].Flags["damage_taken_this_turn"] = 1
		recordDealtDamageToPlayer(src, t.Seat) // dealt_damage_to_you.go
		gs.Seats[t.Seat].Flags["lost_life_this_turn"] += modified
		gs.Seats[t.Seat].Flags["life_lost_this_turn"] += modified
		gs.LogEvent(Event{
			Kind:   "damage",
			Seat:   controllerSeat(src),
			Target: t.Seat,
			Source: sourceName(src),
			Amount: modified,
		})
		gs.LogEvent(Event{
			Kind:   "life_change",
			Seat:   t.Seat,
			Source: sourceName(src),
			Amount: -modified,
			Details: map[string]interface{}{
				"from": gs.Seats[t.Seat].Life + modified,
				"to":   gs.Seats[t.Seat].Life,
			},
		})
		// Fire life_change trigger so Exquisite Blood can react to any life loss.
		FireCardTrigger(gs, "life_change", map[string]interface{}{
			"seat":   t.Seat,
			"amount": -modified,
			"source": sourceName(src),
		})
		// Fire life_lost trigger so Valgavoth, Lich's Mastery, etc. react.
		FireCardTrigger(gs, "life_lost", map[string]interface{}{
			"seat":   t.Seat,
			"amount": modified,
			"source": sourceName(src),
		})
		// Fire noncombat_damage_to_player for Niv-Mizzet Visionary etc.
		// applyDamage in resolve.go is the noncombat path; combat goes
		// through applyCombatDamageToPlayer in combat.go.
		FireCardTrigger(gs, "noncombat_damage_to_player", map[string]interface{}{
			"seat":   t.Seat,
			"amount": modified,
			"source": sourceName(src),
		})
		// §702.179 — Spell/ability damage from a player's source also
		// advances that player's speed (once-per-turn gated). Routed
		// through SpeedDamageReporter for consistency with the combat
		// damage hook.
		SpeedDamageReporter(gs, controllerSeat(src))
		// #1290: "whenever you're dealt damage" and the dealer's own
		// non-combat "whenever this creature deals damage" triggers.
		firePlayerDealtDamageTriggers(gs, src, t.Seat, modified, false)
		fireNoncombatDealerTriggers(gs, src, modified, "player", t.Seat, nil)
	case TargetKindPermanent:
		if t.Permanent == nil {
			return
		}
		modified, cancelled := FireDamageEvent(gs, src, t.Permanent.Controller, t.Permanent, amount)
		if cancelled || modified <= 0 {
			return
		}
		// §614 damage replacement — doublers / +N (see the player branch).
		// Applies to spell/ability damage to a creature too. BEFORE §615.
		if len(gs.DamageReplacements) > 0 {
			ctx := &DamageContext{
				Source:     src,
				SourceName: sourceName(src),
				TargetSeat: t.Permanent.Controller,
				TargetPerm: t.Permanent,
				Kind:       DamageNonCombatCreature,
				Amount:     modified,
			}
			ApplyDamageReplacement(gs, ctx)
			if ctx.Prevented || ctx.Amount <= 0 {
				return
			}
			modified = ctx.Amount
		}
		// §615: apply prevention shields before dealing damage.
		modified = PreventDamageToPermanent(gs, t.Permanent, modified, src)
		if modified <= 0 {
			return
		}
		// CR 120.3d: damage to a creature from a source with wither or
		// infect becomes -1/-1 counters, combat or not (a fight with
		// Massacre Girl, Known Killer's granted wither; tape r16 g1505
		// #383: the damage was marked and wore off at cleanup).
		if src != nil && gs.IsCreatureOf(t.Permanent) &&
			(HasWither(gs, src) || keywordActive(gs, src, "infect")) {
			ApplyWitherDamageToCreature(gs, src, t.Permanent, modified)
		} else {
			t.Permanent.MarkedDamage += modified
		}
		noteDamagedBy(t.Permanent, src, modified)
		dealt = modified
		gs.LogEvent(Event{
			Kind:   "damage",
			Seat:   controllerSeat(src),
			Target: t.Permanent.Controller,
			Source: sourceName(src),
			Amount: modified,
			Details: map[string]interface{}{
				"target_card": t.Permanent.Card.DisplayName(),
			},
		})
		// Fire noncombat_damage_to_creature for Taii Wakeen, Perfect Shot etc.
		FireCardTrigger(gs, "noncombat_damage_to_creature", map[string]interface{}{
			"seat":   t.Permanent.Controller,
			"amount": modified,
			"source": sourceName(src),
			"target": t.Permanent.Card.DisplayName(),
		})
		// #1290: "is dealt damage" (Boros Reckoner) and the dealer's own
		// non-combat "deals damage" triggers.
		firePermanentDealtDamageTriggers(gs, src, t.Permanent, modified, false)
		kind := "permanent"
		if gs.IsCreatureOf(t.Permanent) {
			kind = "creature"
		}
		fireNoncombatDealerTriggers(gs, src, modified, kind, t.Permanent.Controller, t.Permanent)
	}
	return dealt
}

func resolveDraw(gs *GameState, src *Permanent, e *gameast.Draw) {
	count, resolvedCount := evalNumber(gs, src, &e.Count)
	if count <= 0 {
		// A counted amount ("draw a card for each ...") that counts zero
		// draws nothing; the 1-card default is for amounts the parser
		// left unreadable.
		if resolvedCount && isCountedAmount(&e.Count) {
			reportEffectOutcome(gs, false)
			return
		}
		count = 1
	}
	targets := PickTarget(gs, src, e.Target)
	if len(targets) == 0 {
		// Default to source's controller.
		if src != nil {
			targets = []Target{{Kind: TargetKindSeat, Seat: src.Controller}}
		} else {
			targets = []Target{{Kind: TargetKindSeat, Seat: 0}}
		}
	}
	// r179 — success channel. "Draw a card. If you do, ..." succeeds only
	// if a card actually moved library->hand; a draw from an empty or
	// short library reports FAILURE even though it still logs a "draw"
	// event (see prior_action_r179.go).
	anyDrawn := false
	for _, t := range targets {
		seat, ok := seatFromTarget(t)
		if !ok {
			continue
		}
		// §614.11: replacement effects fire PER draw-card event. A doubler
		// (Alhammarret's Archive) turns each would_draw into N draws; an
		// alt-win (Laboratory Maniac) cancels the draw and sets Won.
		drawn := 0
		for i := 0; i < count; i++ {
			// CR §702.52 — dredge replaces this would-draw if chosen. A
			// replaced draw is NOT a draw: skip drawOne + IncrementDrawCount.
			if MaybeDredgeReplaceDraw(gs, seat) {
				continue
			}
			if NarsetBlocksDraw(gs, seat) {
				break
			}
			modifiedCount, cancelled := FireDrawEvent(gs, seat, src)
			if cancelled {
				continue
			}
			for k := 0; k < modifiedCount; k++ {
				if _, ok := gs.drawOne(seat); ok {
					drawn++
					IncrementDrawCount(gs, seat)
				}
			}
		}
		gs.LogEvent(Event{
			Kind:   "draw",
			Seat:   controllerSeat(src),
			Target: seat,
			Source: sourceName(src),
			Amount: drawn,
		})
		// Fire draw-trigger observers (Smothering Tithe, Orcish Bowmasters)
		// for each card drawn. Mirrors Python _fire_draw_trigger_observers.
		if drawn > 0 {
			FireDrawTriggerObservers(gs, seat, drawn, false)
			anyDrawn = true
		}
	}
	// r179 report-last: after every nested draw trigger has unwound.
	reportEffectOutcome(gs, anyDrawn)
}

func resolveDiscard(gs *GameState, src *Permanent, e *gameast.Discard) {
	// "Discard any number of cards" (Celes, Illuminate History): the
	// controller chooses how many (amount_choice.go); a following "draw
	// that many" reads it.
	if cs, ok := e.Count.StrVal(); ok && cs == "any" && e.Target.Base == "self" && src != nil {
		resolveAnyDiscard(gs, src, "", anyNumberPer(src, ""), false, false)
		return
	}
	count, resolvedCount := evalNumber(gs, src, &e.Count)
	wholeHand := isWholeHandAmount(&e.Count)
	if count <= 0 && !wholeHand {
		if resolvedCount && isCountedAmount(&e.Count) {
			reportEffectOutcome(gs, false)
			return
		}
		count = 1
	}
	if boundThatPlayerGone(gs, e.Target) {
		reportEffectOutcome(gs, false)
		return
	}
	targets := PickTarget(gs, src, e.Target)
	// A REQUIRED "target player/opponent discards" with no legal target
	// fizzles at the §608.2b resolution gate (stack.go ResolveStackTop)
	// before reaching here, so it never manufactures a target. Untargeted
	// discard shapes that produced no seat fall through to the legacy
	// opponent default below (unchanged behavior).
	if len(targets) == 0 && src != nil && !e.Target.Targeted {
		opps := gs.Opponents(src.Controller)
		if len(opps) > 0 {
			targets = []Target{{Kind: TargetKindSeat, Seat: opps[0]}}
		}
	}
	// r179 — success channel. "Discard a card. If you do, draw a card"
	// (Conspiracy Theorist, Akoum Flameseeker, Gristle Glutton, Kindle
	// the Carnage) must report FAILURE from an empty hand.
	anyDiscarded := false
	for _, t := range targets {
		seat, ok := seatFromTarget(t)
		if !ok {
			continue
		}
		n := count
		if wholeHand {
			// "Discard your hand" / "each player discards their hand".
			n = len(gs.Seats[seat].Hand)
		}
		discarded := 0
		if n > 0 {
			discarded = discardN(gs, seat, n, e.ChosenBy)
		}
		if discarded > 0 {
			anyDiscarded = true
		}
		gs.LogEvent(Event{
			Kind:   "discard",
			Seat:   controllerSeat(src),
			Target: seat,
			Source: sourceName(src),
			Amount: discarded,
		})
	}
	// r179 report-last.
	reportEffectOutcome(gs, anyDiscarded)
}

// DiscardCard moves a specific card from hand to graveyard and fires the
// card_discarded trigger. All discard paths should route through this to
// ensure Liliana's Caress, Waste Not, Tergrid, etc. see every discard.
func DiscardCard(gs *GameState, card *Card, seat int) {
	if gs == nil || card == nil || seat < 0 || seat >= len(gs.Seats) {
		return
	}
	gs.Seats[seat].Turn.Discarded++
	// Write gs.Flags["discarded_N"] so the "opponent_discarded_this_turn"
	// condition check in evalCondition can detect discard events.
	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	gs.Flags["discarded_"+strconv.Itoa(seat)]++
	// CR §702.187: record per-card discard turn so Mayhem can later check
	// "if you discarded it this turn." Mayhem casts from graveyard, so
	// only track when the card lands in the graveyard (NecropotenceSkipsDraw
	// reroutes to exile, which makes the card un-mayhem-able anyway).
	if HasMayhem(card) {
		if gs.MayhemDiscards == nil {
			gs.MayhemDiscards = map[*Card]int{}
		}
		gs.MayhemDiscards[card] = gs.Turn
	}
	dest := "graveyard"
	if NecropotenceSkipsDraw(gs, seat) {
		dest = "exile"
	}
	// CR §702.35a — Madness replacement: if the card has madness and
	// Necropotence isn't already rerouting, exile via OnDiscardMadness
	// instead of going to the graveyard. OnDiscardMadness does the
	// zone move + bookkeeping + ZoneCastPermission registration; the
	// card_discarded trigger still fires below with exiled=true so
	// Liliana's Caress / Waste Not / Tergrid see the discard.
	madnessExiled := false
	if dest == "graveyard" && HasMadness(card) {
		if OnDiscardMadness(gs, seat, card) {
			madnessExiled = true
		}
	}
	if !madnessExiled {
		MoveCard(gs, card, seat, "hand", dest, "discard")
	}
	FireCardTrigger(gs, "card_discarded", map[string]interface{}{
		"card":           card,
		"card_name":      card.DisplayName(),
		"discarder_seat": seat,
		"is_permanent":   cardIsPermanentType(card),
		"exiled":         dest == "exile" || madnessExiled,
		"madness_exile":  madnessExiled,
	})
	// AST "whenever you discard a card" payoffs — the per_card fan-out above
	// reaches only bespoke handlers; the AST walk reaches every parsed
	// discard trigger (r63 PROGRESSION saturation finding).
	FireDiscardASTTriggers(gs, seat)
}

func DiscardN(gs *GameState, seat, n int, policy string) int {
	return discardN(gs, seat, n, policy)
}

func discardN(gs *GameState, seat, n int, policy string) int {
	if seat < 0 || seat >= len(gs.Seats) {
		return 0
	}
	s := gs.Seats[seat]
	moved := 0
	for i := 0; i < n && len(s.Hand) > 0; i++ {
		idx := 0
		if policy == "random" && gs.Rng != nil && len(s.Hand) > 1 {
			idx = gs.Rng.Intn(len(s.Hand))
		}
		c := s.Hand[idx]
		DiscardCard(gs, c, seat)
		moved++
	}
	return moved
}

const halfTargetLibraryRoundedDown = "half_target_library_rounded_down"

// HalfTargetLibraryRoundedUp is a dynamic mill count for a locked player target.
const HalfTargetLibraryRoundedUp = "half_target_library_rounded_up"

func resolveMill(gs *GameState, src *Permanent, e *gameast.Mill) {
	if e.Count.IsStr && (e.Count.Str == halfTargetLibraryRoundedDown || e.Count.Str == HalfTargetLibraryRoundedUp) {
		// Use only the announced seats that survived the stack legality check.
		seats := stackPlayerTargets(gs.announcedTargets)
		results := millBatchBySeat(gs, seats, func(seat int) int {
			librarySize := len(gs.Seats[seat].Library)
			if e.Count.Str == HalfTargetLibraryRoundedUp {
				return (librarySize + 1) / 2
			}
			return librarySize / 2
		}, src)
		logMillResults(gs, src, results)
		return
	}
	count, resolved := evalNumber(gs, src, &e.Count)
	if !resolved {
		count = 1
	}
	if count <= 0 {
		return
	}
	if optionalPlayerMill(e) != nil {
		// A declared empty list is legal. Use only the surviving stack targets.
		seats := stackPlayerTargets(gs.announcedTargets)
		logMillResults(gs, src, MillBatch(gs, seats, count, src))
		return
	}
	var targets []Target
	if n := len(gs.resolvingItems); n > 0 {
		item := gs.resolvingItems[n-1]
		if seat, locked := item.CostMeta[millTriggerSeatKey].(int); locked && item.Effect == e {
			targets = []Target{{Kind: TargetKindSeat, Seat: seat}}
			if src != nil && src.Controller != item.Controller {
				// The trigger keeps its controller if its source changes hands.
				source := *src
				source.Controller = item.Controller
				src = &source
			}
		}
	}
	if len(targets) == 0 {
		if boundThatPlayerGone(gs, e.Target) {
			return
		}
		targets = PickTarget(gs, src, e.Target)
	}
	// A REQUIRED "target player/opponent mills" with no legal target fizzles
	// at the §608.2b resolution gate (stack.go ResolveStackTop) before
	// reaching here, so it never manufactures a target. Untargeted mill
	// shapes that produced no seat fall through to the legacy opponent
	// default below (unchanged behavior).
	if len(targets) == 0 && src != nil && !e.Target.Targeted {
		opps := gs.Opponents(src.Controller)
		if len(opps) > 0 {
			targets = []Target{{Kind: TargetKindSeat, Seat: opps[0]}}
		}
	}
	seats := make([]int, 0, len(targets))
	for _, t := range targets {
		if seat, ok := seatFromTarget(t); ok {
			seats = append(seats, seat)
		}
	}
	if e.Count.IsStr && e.Count.Str == RepeatMillTwoOnSharedNonlandColor {
		resolveRepeatMillTwo(gs, src, seats)
		return
	}
	logMillResults(gs, src, MillBatch(gs, seats, count, src))
}

func logMillResults(gs *GameState, src *Permanent, results []MillResult) {
	for _, result := range results {
		gs.LogEvent(Event{
			Kind:   "mill",
			Seat:   controllerSeat(src),
			Target: result.Seat,
			Source: sourceName(src),
			Amount: len(result.Cards),
		})
	}
}

func resolveGainLife(gs *GameState, src *Permanent, e *gameast.GainLife) {
	amount, _ := evalNumber(gs, src, &e.Amount)
	if amount <= 0 {
		return
	}
	targets := PickTarget(gs, src, e.Target)
	if len(targets) == 0 {
		// Default to source's controller.
		if src != nil {
			targets = []Target{{Kind: TargetKindSeat, Seat: src.Controller}}
		}
	}
	totalGained := 0
	defer func() { chainSetAmount(gs, totalGained) }()
	for _, t := range targets {
		seat, ok := seatFromTarget(t)
		if !ok {
			continue
		}
		// §614 would_gain_life replacement chain (doublers / deltas /
		// can't-gain / opponent-gain→loss) is applied INSIDE GainLife now,
		// so every lifegain source is covered uniformly. GainLife returns
		// the post-replacement amount actually gained (0 if cancelled).
		gained := GainLife(gs, seat, amount, sourceName(src))
		if gained <= 0 {
			continue
		}
		totalGained += gained
		gs.LogEvent(Event{
			Kind:   "gain_life",
			Seat:   controllerSeat(src),
			Target: seat,
			Source: sourceName(src),
			Amount: gained,
		})
	}
}

func resolveLoseLife(gs *GameState, src *Permanent, e *gameast.LoseLife) {
	// "Half" amount: CR §107.1b — when an amount references the player's
	// current life total ("each player loses half their life", Pox Plague,
	// Fraying Omnipotence), the value is computed per-target at resolution
	// time. evalNumber has no string case for "half"; treat it specially
	// here so each target loses half of THEIR current life. The card's
	// "round up"/"round down" Static modifier is captured separately in
	// the AST — we conservatively round down (Pox Plague's semantics);
	// rounding-up cards differ by at most 1 life per target, well within
	// the goldilocks observable-change bar.
	amount, _ := evalNumber(gs, src, &e.Amount)
	halfPerTarget := false
	if amount <= 0 {
		if s, ok := e.Amount.StrVal(); ok && strings.ToLower(strings.TrimSpace(s)) == "half" {
			halfPerTarget = true
		}
	}
	if amount <= 0 && !halfPerTarget {
		return
	}
	if boundThatPlayerGone(gs, e.Target) {
		return
	}
	targets := PickTarget(gs, src, e.Target)
	if len(targets) == 0 && src != nil {
		// "each player" filter and unparsed actors collapse to no target;
		// fan out to every seated player so cards like Pox Plague /
		// Fraying Omnipotence ("each player loses ...") still resolve.
		base := strings.ToLower(strings.TrimSpace(e.Target.Base))
		if halfPerTarget || base == "player" || base == "each_player" || base == "each player" {
			for i, s := range gs.Seats {
				if s != nil && !s.Lost {
					targets = append(targets, Target{Kind: TargetKindSeat, Seat: i})
				}
			}
		}
		// A genuinely-REQUIRED "target opponent/player loses life" with no
		// legal target fizzles at the §608.2b resolution gate in stack.go
		// (ResolveStackTop) BEFORE reaching this handler — it never reaches
		// the manufacture-a-target path below. For UNTARGETED shapes that
		// still found no seat (e.g. an unparsed "opponent" actor), preserve
		// the legacy opponent default so non-targeted drains still resolve.
		if len(targets) == 0 && !e.Target.Targeted {
			opps := gs.Opponents(src.Controller)
			if len(opps) > 0 {
				targets = []Target{{Kind: TargetKindSeat, Seat: opps[0]}}
			} else {
				targets = []Target{{Kind: TargetKindSeat, Seat: src.Controller}}
			}
		}
	}
	// #1513 — "loses N life for each <X>": the exporter keeps only N.
	perEach := ""
	if n, ok := e.Amount.IntVal(); ok && n > 0 {
		perEach, _ = loseLifePerEachClause(loseLifePerEachRaw(gs, e), n)
	}
	// #1290 — "you gain life equal to the life lost this way".
	totalLost := 0
	defer func() {
		chainAddLifeLost(gs, totalLost)
		chainSetAmount(gs, totalLost)
	}()
	for _, t := range targets {
		seat, ok := seatFromTarget(t)
		if !ok {
			continue
		}
		perTargetAmount := amount
		if perEach != "" {
			if k, ok := loseLifePerEachCount(gs, src, perEach, seat); ok {
				perTargetAmount = amount * k
				if perTargetAmount <= 0 {
					continue
				}
			}
		}
		if halfPerTarget {
			if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
				continue
			}
			perTargetAmount = gs.Seats[seat].Life / 2
			if perTargetAmount <= 0 {
				continue
			}
		}
		// "Your life total can't change" (Teferi's Protection): no life
		// is lost, so none counts as "lost this way".
		if s := gs.Seats[seat]; s != nil && s.Flags != nil && s.Flags["life_cant_change"] > 0 {
			gs.LogEvent(Event{Kind: "life_change_prevented", Seat: seat, Source: sourceName(src),
				Amount: perTargetAmount, Details: map[string]interface{}{"reason": "life_cant_change"}})
			continue
		}
		// §614: would_lose_life replacement chain.
		modified, cancelled := FireLoseLifeEvent(gs, seat, perTargetAmount, src)
		if cancelled || modified <= 0 {
			continue
		}
		beforeLife := gs.Seats[seat].Life
		gs.Seats[seat].Life -= modified
		totalLost += modified
		gs.LogEvent(Event{
			Kind:   "lose_life",
			Seat:   controllerSeat(src),
			Target: seat,
			Source: sourceName(src),
			Amount: modified,
		})
		gs.LogEvent(Event{
			Kind:   "life_change",
			Seat:   seat,
			Source: sourceName(src),
			Amount: -modified,
			Details: map[string]interface{}{
				"from": beforeLife,
				"to":   gs.Seats[seat].Life,
			},
		})
		// Fire life_change trigger so Exquisite Blood can react to any life loss.
		FireCardTrigger(gs, "life_change", map[string]interface{}{
			"seat":   seat,
			"amount": -modified,
			"source": sourceName(src),
		})
		if seat >= 0 && seat < len(gs.Seats) && gs.Seats[seat] != nil {
			gs.Seats[seat].Turn.LifeLost += modified
			if gs.Seats[seat].Flags == nil {
				gs.Seats[seat].Flags = map[string]int{}
			}
			gs.Seats[seat].Flags["lost_life_this_turn"] += modified
			gs.Seats[seat].Flags["life_lost_this_turn"] += modified
		}
		// Fire life_lost trigger so Lich's Mastery and similar observers
		// can react. Mirrors the life_gained pattern in GainLife (state.go).
		FireCardTrigger(gs, "life_lost", map[string]interface{}{
			"seat":   seat,
			"amount": modified,
			"source": sourceName(src),
		})
	}
}

func resolveSetLife(gs *GameState, src *Permanent, e *gameast.SetLife) {
	amount, _ := evalNumber(gs, src, &e.Amount)
	targets := PickTarget(gs, src, e.Target)
	if len(targets) == 0 && src != nil {
		targets = []Target{{Kind: TargetKindSeat, Seat: src.Controller}}
	}
	for _, t := range targets {
		seat, ok := seatFromTarget(t)
		if !ok {
			continue
		}
		prevLife := gs.Seats[seat].Life
		gs.Seats[seat].Life = amount
		gs.LogEvent(Event{
			Kind:   "set_life",
			Seat:   controllerSeat(src),
			Target: seat,
			Source: sourceName(src),
			Amount: amount,
		})
		gs.LogEvent(Event{
			Kind:   "life_change",
			Seat:   seat,
			Source: sourceName(src),
			Amount: amount - prevLife,
			Details: map[string]interface{}{
				"from": prevLife,
				"to":   amount,
			},
		})
		// Fire life_change trigger so Exquisite Blood can react to set-life effects.
		FireCardTrigger(gs, "life_change", map[string]interface{}{
			"seat":   seat,
			"amount": amount - prevLife,
			"source": sourceName(src),
		})
	}
}

// -----------------------------------------------------------------------------
// Battlefield operations
// -----------------------------------------------------------------------------

func resolveDestroy(gs *GameState, src *Permanent, e *gameast.Destroy) {
	targets := PickTargetHarmful(gs, src, e.Target)
	// r179 — success channel. No legal target, or an indestructible
	// one, reports FAILURE.
	var permanents []*Permanent
	for _, target := range targets {
		if target.Kind == TargetKindPermanent && target.Permanent != nil {
			permanents = append(permanents, target.Permanent)
		}
	}
	// "... with mana value X whose controller was dealt combat damage by
	// this creature this turn" (each_destroy_qualifiers.go).
	permanents = eachDestroyQualifiers(gs, src, e, permanents)
	chainRecordPerms(gs, permanents) // #1290: "that permanent's mana value"
	anyDestroyed := DestroyPermanents(gs, permanents, src, !sourceForbidsRegeneration(src)) > 0
	reportEffectOutcome(gs, anyDestroyed)
}

func resolveExile(gs *GameState, src *Permanent, e *gameast.Exile) {
	// One instruction moves everything it names at once (CR 603.10a).
	beginLeaveGroup(gs)
	defer endLeaveGroup(gs)
	// Check if this is targeting a spell on the stack (e.g. Ashiok's Erasure).
	base := normalizeBase(e.Target.Base)
	// "Exile All Suns' Dawn." — an instant or sorcery exiling itself as
	// part of its own resolution. The card is on the stack, not the
	// battlefield, so the permanent path below did nothing and the spell
	// went to the graveyard (tape r6 g503/g504). Route it to exile when
	// it finishes resolving.
	if base == "self" && markResolvingSpellExiled(gs, src) {
		reportEffectOutcome(gs, true)
		return
	}
	// r179 — success channel. Each early return below fires only when
	// its sub-handler reported that it DID exile something, so each one
	// reports success; the battlefield loop at the bottom reports
	// whether any target actually left.
	if base == "spell" || base == "instant_or_sorcery_spell" {
		if exileStackSpell(gs, src, e.Target) {
			reportEffectOutcome(gs, true)
			return
		}
	}

	// "Exile target <type> card from a graveyard" (astload
	// graveyard_exile.go): a card in a graveyard, never a permanent on the
	// battlefield, even when no such card is left.
	if filterHasExtra(e.Target, "from_graveyard") {
		reportEffectOutcome(gs, exileFromGraveyard(gs, src, e))
		return
	}

	// Check if this is targeting a card in a graveyard (instants/sorceries
	// can't be permanents on the battlefield).
	if isGraveyardBounceFilter(base) {
		if exileFromGraveyard(gs, src, e) {
			reportEffectOutcome(gs, true)
			return
		}
	}

	// "Exile target card" with no further type qualification — printed
	// text like Soul-Guide Lantern's "exile target card from a graveyard".
	// The parser strips the "from a graveyard" hint, leaving Filter.Base
	// = "card". Cards aren't permanents, so PickTarget will return
	// nothing on the battlefield; fall through to a graveyard search.
	if base == "card" {
		if exileFromGraveyard(gs, src, e) {
			reportEffectOutcome(gs, true)
			return
		}
	}

	// "Exile the top card(s) of your library" — Filter.Base
	// "library_top" (Abbot of Keral Keep / Aerial Caravan impulse
	// family, 84 corpus shapes). No battlefield permanent matches this
	// base, so the harmful pick below found nothing and the exile
	// silently NO-OPED — the impulse-draw mechanic's exile half never
	// happened, leaving the paired play_exiled_cards grant with nothing
	// to play (r63 OUTCOME phase-7 finding).
	if base == "library_top" {
		seat := controllerSeat(src)
		n := 1
		if e.Target.Count != nil {
			if v, ok := e.Target.Count.IntVal(); ok && v > 0 {
				n = v
			}
		}
		movedTop := 0
		if seat >= 0 && seat < len(gs.Seats) && gs.Seats[seat] != nil {
			lib := gs.Seats[seat]
			for i := 0; i < n && len(lib.Library) > 0; i++ {
				MoveCard(gs, lib.Library[0], seat, "library", "exile", "exile_library_top")
				movedTop++
			}
		}
		// r179 — an empty library exiles nothing: FAILURE.
		reportEffectOutcome(gs, movedTop > 0)
		return
	}

	// FLICKER / BLINK detection (r63 mechanic audit): "exile … then return
	// it to the battlefield" parses to a bare Exile node whose return clause
	// is lost from the AST. When the source spell's raw carries an immediate
	// flicker clause, route each target through FlickerPermanent (exile +
	// immediate return as a NEW object with ETB) instead of a plain exile.
	// See flicker_r63.go.
	// "Whenever a creature an opponent controls dies, exile it" (Patron of
	// the Vein): "it" is the card that died, now in its owner's graveyard.
	if isPronounBase(e.Target.Base) {
		if ep := eventObjectOther(gs, src); ep != nil && !IsEffectivelyOnBattlefield(gs, ep) {
			reportEffectOutcome(gs, exileDiedCardFromGraveyard(gs, ep.Card))
			return
		}
	}
	isFlicker, flickerYourControl := exileFlickerSpec(src)
	// DELAYED flicker (Flickerwisp / Otherworldly Journey / Long Road Home):
	// exile now, return as a new object at the next end step. Before r63 these
	// dropped the return clause and exiled the permanent forever.
	isDelayedFlicker, delayedYourControl, delayedPlusOne := exileDelayedFlickerSpec(src)

	// CR 610.3: an exile "until this leaves the battlefield", or one whose
	// card is returned by the source's linked leaves ability, is held by
	// the source (exile_until_leaves.go). If the source has already left
	// before the exile happens, nothing is exiled (610.3a, 610.3b).
	linked := exileLinksToSource(src, e)
	if linked && e.Until == "leaves_battlefield" && !permanentOnBattlefield(gs, src) {
		reportEffectOutcome(gs, false)
		return
	}
	targets := PickTargetHarmful(gs, src, e.Target)
	// r179 — success channel for the battlefield / player-targeted arms.
	anyExiled := false
	var instruction exileInstruction
	defer EndTriggerBatch(gs, BeginTriggerBatch(gs))
	defer func() { instruction.fire(gs) }()
	for _, t := range targets {
		switch t.Kind {
		case TargetKindPermanent:
			if t.Permanent == nil {
				continue
			}
			chainRecordPerms(gs, []*Permanent{t.Permanent}) // #1290
			if isFlicker && t.Permanent.Card != nil {
				controlSeat := t.Permanent.Card.Owner
				if flickerYourControl {
					controlSeat = controllerSeat(src)
				}
				flickerPermanentFace(gs, t.Permanent, controlSeat, exileFlickerTransformed(src))
				anyExiled = true
				continue
			}
			if isDelayedFlicker && t.Permanent.Card != nil {
				card := t.Permanent.Card
				wasToken := t.Permanent.IsToken()
				controlSeat := card.Owner
				if delayedYourControl {
					controlSeat = controllerSeat(src)
				}
				srcName := ""
				if src.Card != nil {
					srcName = src.Card.DisplayName()
				}
				// Exile the target (canonical path — §614 replacements, LTB
				// triggers, token cessation). A token ceases here and will not
				// be found in exile at end step, so it correctly never returns.
				if exilePermanent(gs, t.Permanent, src, &instruction) {
					anyExiled = true
				}
				if !wasToken {
					RegisterDelayedFlickerReturn(gs, card, controlSeat, delayedPlusOne, srcName)
				}
				continue
			}
			// Route through ExilePermanent which runs §614 replacement
			// effects, commander redirect, and fires LTB triggers. Its
			// bool return is the r179 success signal.
			exiledCard, exiledToken := t.Permanent.Card, t.Permanent.IsToken()
			if exilePermanent(gs, t.Permanent, src, &instruction) {
				anyExiled = true
				if linked && !exiledToken && permanentOnBattlefield(gs, src) && cardInExileOf(gs, exiledCard) {
					linkExiledToSource(gs, src, exiledCard, e.Until == "leaves_battlefield")
				}
			}
		case TargetKindSeat:
			// Player-targeted exile (e.g. Bojuka Bog): exile all cards in
			// target player's graveyard.
			seat := t.Seat
			if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
				continue
			}
			// #1190 — "exile the top card of each opponent's library"
			// (Brainstealer Dragon) parses to the same player-filter Exile;
			// it names the LIBRARY, not the graveyard.
			if n, ok := exileTopOfPlayersLibraryCount(resolvingAbilityRaw(gs)); ok {
				lib := gs.Seats[seat]
				for i := 0; i < n && len(lib.Library) > 0; i++ {
					moveCard(gs, lib.Library[0], seat, "library", "exile", "exile_library_top", false, &instruction)
					anyExiled = true
				}
				continue
			}
			if len(gs.Seats[seat].Graveyard) == 0 {
				continue
			}
			cards := make([]*Card, len(gs.Seats[seat].Graveyard))
			copy(cards, gs.Seats[seat].Graveyard)
			for _, c := range cards {
				moveCard(gs, c, seat, "graveyard", "exile", "exile-graveyard", false, &instruction)
			}
			anyExiled = true
			gs.LogEvent(Event{
				Kind:   "exile",
				Seat:   controllerSeat(src),
				Target: seat,
				Source: sourceName(src),
				Amount: len(cards),
				Details: map[string]interface{}{
					"zone":   "graveyard",
					"reason": "exile_graveyard",
				},
			})
		}
	}
	// r179 report-last: after LTB triggers have unwound.
	reportEffectOutcome(gs, anyExiled)
}

func resolveBounce(gs *GameState, src *Permanent, e *gameast.Bounce) {
	// One instruction moves everything it names at once (CR 603.10a).
	beginLeaveGroup(gs)
	defer endLeaveGroup(gs)
	// Check if this is targeting a spell on the stack (e.g. Unsubstantiate).
	base := normalizeBase(e.Target.Base)
	if base == "spell" || base == "instant_or_sorcery_spell" {
		// Try to bounce a spell from the stack back to owner's hand.
		if bounceStackSpell(gs, src, e.Target) {
			reportEffectOutcome(gs, true)
			return
		}
		// "Return target spell or permanent to its owner's hand"
		// (Venser, Shaper Savant; astload marks it or_permanent): no spell
		// to return, so a permanent (#1507).
		if filterHasExtra(e.Target, "or_permanent") {
			retargeted := *e
			retargeted.Target.Base = "permanent"
			retargeted.Target.Extra = nil
			e = &retargeted
			base = "permanent"
		}
	}

	// Check if this is targeting a card in a graveyard (e.g. Archaeomancer:
	// "return instant or sorcery card from your graveyard to your hand").
	// Instants and sorceries can't be on the battlefield as permanents, so
	// when the filter base is instant/sorcery, search the graveyard instead.
	if isGraveyardBounceFilter(base) || filterHasExtra(e.Target, "from_graveyard") {
		if bounceFromGraveyard(gs, src, e) {
			reportEffectOutcome(gs, true)
			return
		}
		// "from your graveyard" with nothing there to return does
		// nothing: it must not fall through to a battlefield bounce
		// (tape r8 g702: Court of Ardenvale bounced opponents' creatures).
		if filterHasExtra(e.Target, "from_graveyard") {
			reportEffectOutcome(gs, false)
			return
		}
	}

	// CR §603.10 look-back self-recursion: a dies / leaves-the-battlefield
	// trigger that returns THIS card ("when ~ dies, return this card to your
	// hand") resolves AFTER the source has already left the battlefield, so
	// the card sits in the graveyard (or exile) — not on the battlefield —
	// when the bounce resolves. PickTargetHarmful only scans battlefields and
	// finds nothing, silently dropping the return (Michelangelo, On the Scene;
	// PROGRESSION r63 — same anti-pattern as the Dread / God-Eternal Oketra
	// self-shuffle fixes). Move the card from its real zone. The live
	// self-bounce (source still on the battlefield) falls through to the
	// normal PickTargetHarmful path below.
	// "When this Aura is put into a graveyard from the battlefield, return
	// it to its owner's hand" (Giant Inheritance, Rancor-style; tape r13
	// g1205 #1753): the pronoun base ("that_thing" / "it") names the source
	// when the trigger's event object is the source itself or unset.
	selfPronoun := false
	if base == "that_thing" || base == "it" {
		if ev := resolvingTriggerEventObject(gs); ev == nil || ev == src {
			selfPronoun = true
		}
	}
	if (base == "self" || selfPronoun) && src != nil && src.Card != nil && !permanentOnBattlefield(gs, src) {
		if bounceSelfAfterLeave(gs, src, e) {
			reportEffectOutcome(gs, true)
			return
		}
	}

	// Harmful intent (r63 OUTCOME phase-6 fix): bounce removes a
	// permanent against its controller's interest, same as destroy/
	// exile. The neutral pick scored own and opponent 0/0 categories
	// (lands, artifacts, enchantments) as a TIE at 0 and candidate
	// order picked the caster's OWN land first — "return target land
	// to its owner's hand" bounced the controller's tapped land (Aven
	// Fogbringer / Glowing Anemone, the standing phase-4 residuals;
	// same root cause as the destroy-own-land cluster already fixed
	// via PickTargetHarmful — finding #2). Filters restricted to "you
	// control" still resolve within the own side.
	targets := PickTargetHarmful(gs, src, e.Target)
	// r179 — success channel. "Return up to one other target permanent
	// you control to its owner's hand. If you do, ..." (Mirkwood
	// Nurturer) reports FAILURE when nothing was returned.
	anyBounced := false
	for _, t := range targets {
		if t.Kind != TargetKindPermanent || t.Permanent == nil {
			continue
		}
		dest := "hand"
		switch e.To {
		case "top_of_library":
			dest = "library_top"
		case "bottom_of_library":
			dest = "library_bottom"
		}
		// Route through BouncePermanent which runs commander redirect
		// (§903.9b) and fires LTB triggers. Its bool return is the r179
		// success signal.
		chainRecordPerms(gs, []*Permanent{t.Permanent}) // #1290
		if BouncePermanent(gs, t.Permanent, src, dest) {
			anyBounced = true
		}
	}
	// r179 report-last: after LTB triggers have unwound.
	reportEffectOutcome(gs, anyBounced)
}

// simplifyDistributeCreatureFilter recovers a plain creature target
// filter from the verbose bases the parser emits for "distribute N
// counters among …" effects ("one, two, or three target creatures",
// "up to three target creatures", "any number of target creatures you
// control", "target creatures"). Returns ok=false for non-creature bases
// (e.g. "any number of target elves", vehicles) so they keep their
// existing behavior rather than being mis-broadened. Distribute collapses
// to a single greedy target, so a single-target creature filter suffices.
func simplifyDistributeCreatureFilter(f gameast.Filter) (gameast.Filter, bool) {
	noun := strings.ToLower(strings.TrimSpace(f.Base))
	if i := strings.LastIndex(noun, "target "); i >= 0 {
		noun = strings.TrimSpace(noun[i+len("target "):])
	}
	// Only handle the plain creature family — bail on typed/compound nouns
	// ("vehicles and/or creatures", "creatures, then you gain life …").
	isCreature := noun == "creature" || noun == "creatures" ||
		noun == "creatures you control" || noun == "creature you control"
	if !isCreature {
		return gameast.Filter{}, false
	}
	nf := gameast.Filter{Base: "creature", Targeted: true}
	if strings.Contains(noun, "you control") || f.YouControl {
		nf.YouControl = true
	}
	return nf, true
}

// bounceSelfAfterLeave moves the source's own Card from the graveyard or
// exile to the bounce destination — the resolution path for a self-return
// dies/LTB trigger whose source has already left the battlefield (see the
// CR §603.10 note in resolveBounce). Returns false if the card is not in a
// non-battlefield zone (already moved by an earlier effect).
func bounceSelfAfterLeave(gs *GameState, src *Permanent, e *gameast.Bounce) bool {
	if gs == nil || src == nil || src.Card == nil {
		return false
	}
	dest := "hand"
	toZone := "hand"
	switch e.To {
	case "top_of_library":
		dest, toZone = "library_top", "library"
	case "bottom_of_library":
		dest, toZone = "library_bottom", "library"
	}
	owner := src.Owner
	if owner < 0 || owner >= len(gs.Seats) {
		owner = src.Controller
	}
	for seatIdx := range gs.Seats {
		seat := gs.Seats[seatIdx]
		for _, z := range []string{"graveyard", "exile"} {
			if removeFromZone(seat, src.Card, z) {
				gs.moveToZone(owner, src.Card, dest)
				FireZoneChangeTriggers(gs, src, src.Card, z, toZone)
				gs.LogEvent(Event{
					Kind:   "bounce",
					Seat:   owner,
					Source: sourceName(src),
					Details: map[string]interface{}{
						"self_after_leave": true,
						"from_zone":        z,
						"to":               dest,
					},
				})
				return true
			}
		}
	}
	return false
}

// isGraveyardBounceFilter returns true if the filter base refers to a card
// type that can only exist in a graveyard (not on the battlefield).
func isGraveyardBounceFilter(base string) bool {
	switch base {
	case "instant", "sorcery", "instant or sorcery", "instant_or_sorcery":
		return true
	}
	return false
}

// bounceFromGraveyard finds a matching card in a graveyard and moves it to
// the controller's hand (or other destination). Used for "return instant/sorcery
// card from your graveyard to your hand" effects.
func bounceFromGraveyard(gs *GameState, src *Permanent, e *gameast.Bounce) bool {
	if src == nil {
		return false
	}
	seat := src.Controller

	// Determine which graveyard to search.
	searchSeat := seat // Default: own graveyard.
	if e.Target.OpponentControls {
		opps := gs.Opponents(seat)
		if len(opps) == 0 {
			return false
		}
		searchSeat = opps[0]
	}

	// Find a matching card. "Return target card from your graveyard"
	// (#1465 r5: Regrowth) picks the best one — the highest mana value,
	// nonland first — rather than whatever went there first.
	gy := gs.Seats[searchSeat].Graveyard
	idx := -1
	best := -1
	for i, c := range gy {
		if c == nil || !cardMatchesFilter(c, e.Target) {
			continue
		}
		if !filterHasExtra(e.Target, "from_graveyard") {
			idx = i
			break
		}
		score := manaCostOf(c) + 1
		if cardHasType(c, "land") {
			score = 0
		}
		if score > best {
			best, idx = score, i
		}
	}
	if idx == -1 {
		return false
	}

	c := gy[idx]

	// Court of Ardenvale: "If you're the monarch, return that permanent
	// card to the battlefield instead."
	if filterHasExtra(e.Target, "monarch_to_battlefield") && IsMonarch(gs, seat) && CardCanEnterBattlefield(c) {
		return ReanimateCardUnderControl(gs, c, searchSeat, seat, false, sourceName(src))
	}

	dest := "hand"
	switch e.To {
	case "top_of_library":
		dest = "library_top"
	case "bottom_of_library":
		dest = "library_bottom"
	}
	MoveCard(gs, c, searchSeat, "graveyard", dest, "bounce-from-gy")
	return true
}

// bounceStackSpell removes a matching spell from the stack and puts its card
// into the owner's hand. Returns true if a spell was bounced.
func bounceStackSpell(gs *GameState, src *Permanent, filter gameast.Filter) bool {
	srcSeat := controllerSeat(src)
	for i := len(gs.Stack) - 1; i >= 0; i-- {
		si := gs.Stack[i]
		if si == nil || si.Countered || si.Card == nil {
			continue
		}
		// Don't bounce your own spells (MVP heuristic).
		if si.Controller == srcSeat {
			continue
		}
		if !isStackItemSpell(si) {
			continue
		}
		// Bounce: remove from stack, put card in owner's hand.
		owner := si.Card.Owner
		gs.Stack = append(gs.Stack[:i], gs.Stack[i+1:]...)
		MoveCard(gs, si.Card, owner, "stack", "hand", "bounce-from-stack")
		gs.LogEvent(Event{
			Kind:   "bounce",
			Seat:   srcSeat,
			Target: owner,
			Source: sourceName(src),
			Details: map[string]interface{}{
				"target_card": si.Card.DisplayName(),
				"from":        "stack",
			},
		})
		return true
	}
	return false
}

// exileFromGraveyard finds a matching card in a graveyard and exiles it.
// Used for effects that exile instant/sorcery cards from graveyards.
func exileFromGraveyard(gs *GameState, src *Permanent, e *gameast.Exile) bool {
	if src == nil {
		return false
	}
	if q := e.Target.Quantifier; (q == "all" || q == "each") && filterHasExtra(e.Target, "from_graveyard") {
		return exileAllFromGraveyards(gs, src, e)
	}
	seat := src.Controller

	// "Your graveyard" is the controller's; "an opponent's" is theirs. An
	// unqualified graveyard exile is graveyard hate, so the opponents'
	// graveyards come first and the controller's own only as a fallback.
	// (Searching the controller's own graveyard first made Skullsnatcher
	// exile its controller's Reconnaissance Mission after hitting an
	// opponent, tape g7 #1474-#1479.)
	var searchSeats []int
	switch {
	case e.Target.YouControl:
		searchSeats = []int{seat}
	case e.Target.OpponentControls:
		searchSeats = gs.Opponents(seat)
	default:
		searchSeats = append(gs.Opponents(seat), seat)
	}

	// "up to two target cards" exiles up to two; the AI takes them from
	// the first graveyard that has matches.
	want := 1
	if (e.Target.Quantifier == "up_to_n" || e.Target.Quantifier == "n") && e.Target.Count != nil {
		if n, ok := evalNumber(gs, src, e.Target.Count); ok && n > 1 {
			want = n
		}
	}
	for _, searchSeat := range searchSeats {
		if searchSeat < 0 || searchSeat >= len(gs.Seats) || gs.Seats[searchSeat] == nil {
			continue
		}
		var picks []*Card
		for _, c := range gs.Seats[searchSeat].Graveyard {
			if len(picks) < want && cardMatchesFilter(c, e.Target) {
				picks = append(picks, c)
			}
		}
		if len(picks) == 0 {
			continue
		}
		for _, c := range picks {
			chainRecordCard(gs, c) // #1290
			MoveCard(gs, c, searchSeat, "graveyard", "exile", "exile-from-gy")
		}
		return true
	}
	return false
}

// exileAllFromGraveyards — "exile all <type> cards from <whose> graveyard"
// (astload graveyard_mass_exile.go): every matching card in the named
// graveyards. "Target player's graveyard" is one player's: the opponent
// whose graveyard holds the most matching cards (graveyard hate), or the
// controller's own when no opponent's holds any.
func exileAllFromGraveyards(gs *GameState, src *Permanent, e *gameast.Exile) bool {
	seat := src.Controller
	filter := e.Target
	filter.Extra = nil
	for _, x := range e.Target.Extra {
		if x != "all_graveyards" && x != "target_player_graveyard" {
			filter.Extra = append(filter.Extra, x)
		}
	}
	matches := func(s int) int {
		n := 0
		if s >= 0 && s < len(gs.Seats) && gs.Seats[s] != nil {
			for _, c := range gs.Seats[s].Graveyard {
				if cardMatchesFilter(c, filter) {
					n++
				}
			}
		}
		return n
	}
	var seats []int
	switch {
	case filterHasExtra(e.Target, "target_player_graveyard"):
		best, bestN := -1, 0
		for _, o := range gs.LivingOpponents(seat) {
			if n := matches(o); n > bestN {
				best, bestN = o, n
			}
		}
		if best < 0 && !e.Target.OpponentControls && matches(seat) > 0 {
			best = seat
		}
		if best >= 0 {
			seats = []int{best}
		}
	case e.Target.YouControl:
		seats = []int{seat}
	case e.Target.OpponentControls:
		seats = gs.Opponents(seat)
	default: // all graveyards
		for i := range gs.Seats {
			seats = append(seats, i)
		}
	}
	exiled := 0
	for _, s := range seats {
		if s < 0 || s >= len(gs.Seats) || gs.Seats[s] == nil {
			continue
		}
		for _, c := range append([]*Card(nil), gs.Seats[s].Graveyard...) {
			if !cardMatchesFilter(c, filter) {
				continue
			}
			chainRecordCard(gs, c) // #1290
			MoveCard(gs, c, s, "graveyard", "exile", "exile-from-gy")
			exiled++
		}
	}
	return exiled > 0
}

// exileStackSpell removes a matching spell from the stack and exiles its card.
// Returns true if a spell was exiled.
func exileStackSpell(gs *GameState, src *Permanent, filter gameast.Filter) bool {
	srcSeat := controllerSeat(src)
	for i := len(gs.Stack) - 1; i >= 0; i-- {
		si := gs.Stack[i]
		if si == nil || si.Countered || si.Card == nil {
			continue
		}
		if si.Controller == srcSeat {
			continue
		}
		if !isStackItemSpell(si) {
			continue
		}
		// Exile: remove from stack, put card in exile.
		owner := si.Card.Owner
		gs.Stack = append(gs.Stack[:i], gs.Stack[i+1:]...)
		MoveCard(gs, si.Card, owner, "stack", "exile", "exile-from-stack")
		gs.LogEvent(Event{
			Kind:   "exile",
			Seat:   srcSeat,
			Target: owner,
			Source: sourceName(src),
			Details: map[string]interface{}{
				"target_card": si.Card.DisplayName(),
				"from":        "stack",
			},
		})
		return true
	}
	return false
}

func resolveTap(gs *GameState, src *Permanent, e *gameast.TapEffect) {
	targets := PickTarget(gs, src, e.Target)
	// r63 OUTCOME-dimension finding #3: the generic pick is blind to
	// tap-state, so "tap target land" could land on an ALREADY-TAPPED
	// permanent and no-op (7 corpus shapes: Chandra's Revolution,
	// Floodbringer, Mana Leech...). Prefer an UNTAPPED candidate.
	targets = preferTapState(gs, src, e.Target, targets, false)
	// Fallback: if no target found, tap the source permanent — but never
	// for a TARGETED or opponent-scoped filter. A targeted effect with no
	// legal target does nothing (CR 608.2b); Grappling Kraken ("tap target
	// creature an opponent controls") tapped itself (tape r2 g104 #849).
	if len(targets) == 0 && src != nil && !e.Target.Targeted && !e.Target.OpponentControls {
		targets = []Target{{Kind: TargetKindPermanent, Permanent: src, Seat: src.Controller}}
	}
	// r179 — success channel. "Tap target untapped creature you control.
	// If you do, ..." (Energy Tap, Spirit Flare) counts only a real
	// untapped->tapped TRANSITION: landing on an already-tapped
	// permanent accomplishes nothing and reports FAILURE.
	anyTapped := false
	for _, t := range targets {
		if t.Kind == TargetKindPermanent && t.Permanent != nil {
			wasTapped := t.Permanent.Tapped
			t.Permanent.Tapped = true
			gs.LogEvent(Event{Kind: "tap", Source: sourceName(src)})
			// Dispatch tap_event for cards like Magda, Brazen Outlaw
			// and Emmara, Soul of the Accord. Only fire when actually
			// transitioning from untapped to tapped.
			if !wasTapped {
				anyTapped = true
				FireCardTrigger(gs, "tap_event", map[string]interface{}{
					"seat": t.Permanent.Controller,
					"perm": t.Permanent,
				})
				FireTapEventASTTriggers(gs, t.Permanent)
			}
		}
	}
	// r179 report-last: after tap triggers have unwound.
	reportEffectOutcome(gs, anyTapped)
}

func resolveUntap(gs *GameState, src *Permanent, e *gameast.UntapEffect) {
	targets := PickTarget(gs, src, e.Target)
	// r63 OUTCOME-dimension finding #3 (mirror): untap effects landed on
	// already-UNTAPPED permanents and no-oped (22 corpus shapes: Aphetto
	// Alchemist, Cat-Owl, Burst of Energy...). Prefer a TAPPED candidate.
	targets = preferTapState(gs, src, e.Target, targets, true)
	targets = preferOwnTappedMulti(gs, src, e.Target, targets)
	// Fallback: if no target found, untap the source permanent.
	if len(targets) == 0 && src != nil {
		targets = []Target{{Kind: TargetKindPermanent, Permanent: src, Seat: src.Controller}}
	}
	srcSeat := -1
	if src != nil {
		srcSeat = src.Controller
	}
	for _, t := range targets {
		if t.Kind == TargetKindPermanent && t.Permanent != nil {
			// Side-correct greedy (r63 OUTCOME finding #3, multi-pick
			// arm — Tezzeret the Seeker +1): never spend an untap on an
			// OPPONENT's permanent unless the filter explicitly demands
			// it (opponent_controls). The multi-target pick ranks by raw
			// power and happily handed out opponent untaps.
			mandatoryFanOut := e.Target.Quantifier == "each" || e.Target.Quantifier == "all"
			// A target its controller announced is untapped whoever
			// controls it: Maze of Ith untaps the opponent's attacker.
			if t.Permanent.Controller != srcSeat && !e.Target.OpponentControls &&
				!mandatoryFanOut && srcSeat >= 0 && !isAnnouncedTarget(gs, t.Permanent) {
				continue
			}
			// Route through canonical UntapPermanent so the §702.124
			// Inspired trigger fires on tapped→untapped transition, and
			// §122.4 stun counters are consumed instead of untapping.
			// Pre-r60-normalize this path direct-set Tapped=false and
			// emitted a non-canonical `untap` event, silently bypassing
			// both rules. The helper emits the canonical `untap_done`
			// event when the transition lands (carries Source + reason).
			UntapPermanent(gs, t.Permanent, "untap_target_effect")
		}
	}
}

// preferOwnTappedMulti re-picks a multi-target untap ("untap up to three
// lands", "untap two target creatures") from the controller's own tapped
// permanents. The multi-pick ranked every seat's matching permanents, and
// resolveUntap then drops other players' picks (side-correct greedy), so
// in a 4-player game Frantic Search untapped none of its caster's tapped
// lands (tapes r14 g1302, r15 g1401, r16 g1501, g1502). A filter that
// names opponents' permanents keeps the policy's pick.
func preferOwnTappedMulti(gs *GameState, src *Permanent, f gameast.Filter, targets []Target) []Target {
	if src == nil || src.Controller < 0 || f.OpponentControls {
		return targets
	}
	if f.Quantifier != "n" && f.Quantifier != "up_to_n" {
		return targets
	}
	n := 1
	if f.Count != nil {
		if v, ok := f.Count.IntVal(); ok && v > 0 {
			n = v
		}
	}
	out := make([]Target, 0, n)
	for _, t := range legalSinglePermanentTargets(gs, f, src.Controller, src) {
		if len(out) == n {
			break
		}
		if t.Permanent != nil && t.Permanent.Controller == src.Controller && t.Permanent.Tapped {
			out = append(out, t)
		}
	}
	if len(out) == 0 {
		return targets
	}
	return out
}

// preferTapState swaps a tap/untap pick for a same-filter candidate in
// the USEFUL state (untapped for tap effects, tapped for untap effects)
// when the policy's pick would no-op. Single-target picks only; fan-out
// and multi-picks pass through untouched.
func preferTapState(gs *GameState, src *Permanent, f gameast.Filter, targets []Target, wantTapped bool) []Target {
	if len(targets) != 1 || targets[0].Kind != TargetKindPermanent || targets[0].Permanent == nil {
		return targets
	}
	if targets[0].Permanent.Tapped == wantTapped {
		return targets // already useful
	}
	srcSeat := -1
	if src != nil {
		srcSeat = src.Controller
	}
	legal := legalSinglePermanentTargets(gs, f, srcSeat, src)
	// Only side-correct useful candidates: untap YOUR OWN tapped
	// permanents, tap THEIR untapped ones. Crossing sides (untapping an
	// opponent's artifact, tapping your own) is never the greedy play —
	// when no side-correct candidate exists the original pick stands
	// and the effect no-ops, which is the correct decline for optional
	// picks and the harmless legal choice for mandatory ones.
	for i := range legal {
		p := legal[i].Permanent
		if p == nil || p.Tapped != wantTapped {
			continue
		}
		ownGood := (wantTapped && p.Controller == srcSeat) || (!wantTapped && p.Controller != srcSeat)
		if ownGood {
			t := legal[i]
			return []Target{t}
		}
	}
	return targets
}

func resolveGainControl(gs *GameState, src *Permanent, e *gameast.GainControl) {
	targets := PickTarget(gs, src, e.Target)
	newController := 0
	if src != nil {
		newController = src.Controller
	}
	// Gain control only makes sense targeting opponents' permanents. If
	// PickTarget returned nothing useful (parser set you_control:true),
	// fall back to picking an opponent's permanent that matches the filter.
	hasUsable := false
	for _, t := range targets {
		if t.Kind == TargetKindPermanent && t.Permanent != nil && t.Permanent.Controller != newController {
			hasUsable = true
			break
		}
	}
	// "Gain control of all creatures with power 4 or greater" (Mob Rule)
	// with no such creature steals nothing: the fallback is for a single
	// target the parser mis-scoped, never for a mass steal.
	massSteal := e.Target.Quantifier == "all" || e.Target.Quantifier == "each"
	if !hasUsable && src != nil && !massSteal {
		for _, opp := range gs.Opponents(newController) {
			for _, p := range gs.Seats[opp].Battlefield {
				if p != nil {
					targets = []Target{{Kind: TargetKindPermanent, Permanent: p, Seat: opp}}
					hasUsable = true
					break
				}
			}
			if hasUsable {
				break
			}
		}
	}
	for _, t := range targets {
		if t.Kind != TargetKindPermanent || t.Permanent == nil {
			continue
		}
		p := t.Permanent
		oldController := p.Controller
		if oldController == newController {
			continue
		}
		// r102 — the canonical reparent: slice move, §702.95e unpair,
		// §302.6 sickness stamp on the new controller, timestamp, and the
		// §613 layer-2 → layer-7 cache invalidation (the stolen creature
		// loses the old controller's anthem and gains the new one's).
		ApplyControlChange(gs, p, newController)
		// r63 §108.3: ownership NEVER changes on control effects —
		// Permanent.Owner stays Card.Owner.
		if e.Duration == "until_end_of_turn" {
			// Until-EOT steal (Act of Treason class): revert at the §514.2
			// cleanup step. Per the printed "untap it; it gains haste",
			// untap the creature and clear the §302.6 sickness
			// ApplyControlChange just stamped, so it can attack THIS turn
			// (functional haste — no persistent kw:haste flag, which would
			// wrongly stick to the owner's creature after the EOT revert).
			// Mirrors resolveTempControlMod. The stamp is the rule, this
			// clear is the card: the order matters.
			p.Tapped = false
			p.SummoningSick = false
			RegisterTempControlGrant(gs, p, oldController)
		} else if src != nil && permanentOnBattlefield(gs, src) {
			// While-source-on-battlefield steal (Control Magic / Mind Control
			// / Sower of Temptation): the source is a permanent in play, so
			// the steal ends when that source leaves (CR §613.1b). One-shot
			// sorcery steals (src off-battlefield / nil) get no source grant
			// and stay with the new controller as printed.
			RegisterSourceControlGrant(gs, p, oldController, src.Timestamp)
		}
		gs.LogEvent(Event{
			Kind:   "gain_control",
			Seat:   newController,
			Target: oldController,
			Source: sourceName(src),
			Details: map[string]interface{}{
				"target_card": p.Card.DisplayName(),
			},
		})
	}
}

func resolveSacrifice(gs *GameState, src *Permanent, e *gameast.Sacrifice) {
	// One instruction moves everything it names at once (CR 603.10a).
	beginLeaveGroup(gs)
	defer endLeaveGroup(gs)
	// Self-reference shortcut: "sacrifice this creature/enchantment/permanent"
	// — Query.Base reads as "self"/"it"/"this". The generic battlefield
	// iteration below uses matchesPermanent, which has no special case for
	// self bases (they aren't a type or color), so it would never match
	// the source. Sacrifice the source directly here. Covers Pestilence,
	// Pyrohemia, Withering Wisps, Task Mage Assembly, and any other card
	// whose printed text says "sacrifice this <type>".
	// "Sacrifice that permanent": the permanent the resolving trigger is
	// about (Grafted Exoskeleton's "becomes unattached from a permanent").
	if e.Query.Base == "that_permanent" {
		if ref := resolvingTriggerEventPerm(gs); ref != nil {
			wasOnField := permanentOnBattlefield(gs, ref)
			if wasOnField {
				chainRecordSacrificed(gs, ref)
				SacrificePermanent(gs, ref, sourceName(src))
			}
			reportEffectOutcome(gs, wasOnField && !permanentOnBattlefield(gs, ref))
			return
		}
	}
	switch e.Query.Base {
	case "self", "it", "this",
		"that_creature", "that creature",
		"this_creature", "this creature",
		"that_thing", "that":
		// "Create a token … Sacrifice it at the beginning of the next
		// end step" (delayed_rider.go): "it" is the object the pronoun
		// frame names, not the source.
		if isPronounBase(e.Query.Base) {
			if ref := pronounReferent(gs, e.Query); ref != nil && ref != src {
				chainRecordSacrificed(gs, ref)
				SacrificePermanent(gs, ref, sourceName(src))
				reportEffectOutcome(gs, !permanentOnBattlefield(gs, ref))
				return
			}
		}
		// r179 — "sacrifice this enchantment. If you do, ..." (Promise
		// of Bunrei, Standstill, Grave Peril, Awaken the Sky Tyrant,
		// Mystery Key, Flame-Kin War Scout). Success requires the
		// source to actually have been on the battlefield to sacrifice;
		// a §603.10 look-back trigger whose source already left reports
		// FAILURE rather than silently granting the rider.
		if src == nil {
			reportEffectOutcome(gs, false)
			return
		}
		// Behavior unchanged: the call stays unconditional. Success is
		// OBSERVED — it was on the battlefield before and is gone
		// after — so a §603.10 look-back trigger whose source already
		// left, or a §614 replacement that saved it, reports FAILURE.
		wasOnField := permanentOnBattlefield(gs, src)
		if wasOnField {
			chainRecordSacrificed(gs, src) // #1290
		}
		SacrificePermanent(gs, src, sourceName(src))
		reportEffectOutcome(gs, wasOnField && !permanentOnBattlefield(gs, src))
		return
	}

	// Pick actor seat(s).
	actorSeats := []int{}
	switch e.Actor {
	case "controller", "", "self":
		// "self" as an Actor (not a Filter.Base) is a parser shape for
		// "sacrifice a land" / "sacrifice two creatures" where the
		// implied subject is the controller of the source — see Planar
		// Engineering's "typed_spell_effect" Sacrifice clause. Without
		// this alias the actorSeats slice stays empty and the effect
		// silently no-ops.
		if src != nil {
			actorSeats = append(actorSeats, src.Controller)
		}
	case "target_player":
		if src != nil {
			actorSeats = append(actorSeats, gs.Opponents(src.Controller)...)
		}
	case "each_opponent":
		if src != nil {
			actorSeats = append(actorSeats, gs.Opponents(src.Controller)...)
		}
	case "each_other_player":
		// "Each other player sacrifices a creature" (Rampage of the
		// Valkyries, Savra): every player still in the game but the
		// controller.
		if src != nil {
			for i, s := range gs.Seats {
				if s != nil && !s.Lost && i != src.Controller {
					actorSeats = append(actorSeats, i)
				}
			}
		}
	case "each_player":
		// Every non-lost player sacrifices.
		for i, s := range gs.Seats {
			if s != nil && !s.Lost {
				actorSeats = append(actorSeats, i)
			}
		}
	case "that_player_choice", "that_player":
		// "That player" — the resolving trigger's event player when it
		// recorded one (the active player of an "each player's upkeep"
		// trigger: Woebringer Demon); otherwise MVP: pick opponents.
		if seat, ok := thatPlayerEventSeat(gs); ok {
			actorSeats = append(actorSeats, seat)
		} else if boundThatPlayerGone(gs, gameast.Filter{Base: "that_player"}) {
			// The event player left the game: nobody sacrifices.
		} else if src != nil {
			actorSeats = append(actorSeats, gs.Opponents(src.Controller)...)
		}
	}
	// CR §608.2 — when more than one player sacrifices to the same effect,
	// they do so in APNAP order. Reorder actorSeats accordingly (a no-op for
	// single-seat shapes like "sacrifice a land").
	if len(actorSeats) > 1 {
		want := make(map[int]bool, len(actorSeats))
		for _, s := range actorSeats {
			want[s] = true
		}
		ordered := actorSeats[:0:0]
		for _, s := range APNAPOrder(gs) {
			if want[s] {
				ordered = append(ordered, s)
			}
		}
		actorSeats = ordered
	}
	// r179 — success channel. "Sacrifice a creature. If you do, ..."
	// reports FAILURE when the actor has nothing matching to sacrifice.
	anySacrificed := false
	for _, seat := range actorSeats {
		// CR §701.21a — "each player sacrifices" is NOT targeted; the AFFECTED
		// player chooses one of their OWN matching permanents (routed through
		// that seat's hat). Build the candidate pool, then delegate the choice.
		var candidates []*Permanent
		// "a creature other than this creature" / "another creature":
		// the source is not a candidate.
		excludeSrc := filterHasExtra(e.Query, "another")
		for _, p := range gs.Seats[seat].Battlefield {
			if excludeSrc && p == src {
				continue
			}
			if matchesPermanentIn(gs, e.Query, p) {
				candidates = append(candidates, p)
			}
		}
		candidates = keepGreatestSacrificeCandidates(gs, candidates, e.Greatest)
		victim := ChooseForcedSacrifice(gs, seat, candidates, "effect")
		if victim == nil {
			// r179 — no eligible permanent: this seat sacrificed
			// nothing. CR §701.21a — sacrificing moves a permanent
			// you control from the battlefield to its owner's
			// graveyard; with nothing matching there is no such
			// move and the "if you do" rider must not fire.
			continue
		}
		anySacrificed = true
		chainRecordSacrificed(gs, victim) // #1290: "the sacrificed creature's power"
		// Route through SacrificePermanent which runs §614 replacement
		// effects, fires dies/LTB triggers, and handles commander redirect.
		// Sacrifice bypasses indestructible per CR §701.21a.
		SacrificePermanent(gs, victim, sourceName(src))
	}
	// r179 report-last: after dies/LTB triggers have unwound.
	reportEffectOutcome(gs, anySacrificed)
}

func resolveTurnFaceUp(gs *GameState, src *Permanent, e *gameast.TurnFaceUp) {
	targets := PickTarget(gs, src, e.Target)
	if len(targets) == 0 && src != nil {
		targets = []Target{{Kind: TargetKindPermanent, Permanent: src}}
	}
	// "Self"-filter parser confusion: cards like Expose the Culprit print
	// "turn target face-down creature face up" but the AST emits
	// TurnFaceUp{Target: Filter{Base:"self"}} — PickTarget returns the
	// source, which (for an instant) isn't face-down, so TurnFaceUp(src)
	// is a no-op. When the chosen target isn't face-down, fall through
	// to the first face-down creature on any battlefield so the effect
	// resolves against a sensible victim.
	if len(targets) > 0 {
		anyFaceDown := false
		for _, t := range targets {
			if t.Permanent != nil && t.Permanent.Card != nil && t.Permanent.Card.FaceDown {
				anyFaceDown = true
				break
			}
		}
		if !anyFaceDown {
			for _, s := range gs.Seats {
				if s == nil {
					continue
				}
				for _, p := range s.Battlefield {
					if p == nil || p.Card == nil {
						continue
					}
					if p.Card.FaceDown {
						targets = []Target{{Kind: TargetKindPermanent, Permanent: p, Seat: p.Controller}}
						break
					}
				}
				if len(targets) > 0 && targets[0].Permanent != nil &&
					targets[0].Permanent.Card != nil && targets[0].Permanent.Card.FaceDown {
					break
				}
			}
		}
	}
	for _, t := range targets {
		p := t.Permanent
		if p == nil {
			continue
		}
		TurnFaceUp(gs, p, "effect")
		if e.Megamorph {
			if p.Counters == nil {
				p.Counters = map[string]int{}
			}
			p.Counters["+1/+1"]++
			gs.LogEvent(Event{
				Kind:   "counter_added",
				Seat:   p.Controller,
				Source: p.Card.DisplayName(),
				Amount: 1,
				Details: map[string]interface{}{
					"counter_kind": "+1/+1",
					"reason":       "megamorph",
				},
			})
		}
	}
}

func resolveFight(gs *GameState, src *Permanent, e *gameast.Fight) {
	if e.OneSided && biteHitsPlayers(e.B) {
		resolveBiteToPlayers(gs, src, e)
		return
	}
	aTargets := PickTarget(gs, src, e.A)
	bTargets := PickTarget(gs, src, e.B)
	if len(aTargets) == 0 || len(bTargets) == 0 {
		return
	}
	a := aTargets[0].Permanent
	// Two separate "target" words may legally name the same creature (CR
	// 115.3, 701.14c), but the picker choosing the same creature for both
	// halves is never the intended play and usually means a controller
	// constraint was lost in parsing (Domri's "-2: target creature you
	// control fights target creature you don't control" made Lord of the
	// Nazgul fight itself, tape g33 #396-#398). Take B from the candidates
	// other than A; with no other candidate, nothing fights.
	var b *Permanent
	for _, t := range bTargets {
		if t.Permanent != nil && t.Permanent != a {
			b = t.Permanent
			break
		}
	}
	if b == nil && a != nil {
		f := e.B
		f.Quantifier = "n"
		f.Count = gameast.NumInt(2)
		for _, t := range PickTarget(gs, src, f) {
			if t.Permanent != nil && t.Permanent != a {
				b = t.Permanent
				break
			}
		}
	}
	if a == nil || b == nil {
		return
	}
	// CR §701.14a: both fighters deal damage SIMULTANEOUSLY equal to their
	// power. Capture both powers BEFORE dealing any damage so A killing or
	// shrinking B doesn't change the damage B deals back (and vice versa).
	// r84 — widening rule: §701.14a says "equal to its power", which is the
	// EFFECTIVE power, so an anthem or a layer-7b set-power effect has to
	// count. a.Power() is layer-blind; a Humbled 1/1 was fighting for its
	// printed 5.
	aPow := gs.PowerOf(a)
	bPow := gs.PowerOf(b)

	// A always deals damage to B. The damage is dealt BY A (CR §701.14a, NOT
	// combat damage) so it routes through the canonical noncombat-damage path
	// (replacement §614, prevention §615, MarkedDamage, deals-damage triggers)
	// and applies A's deathtouch / lifelink. The old code raw-incremented
	// MarkedDamage, silently skipping lifelink and every deals-damage trigger.
	dealFightDamage(gs, a, b, aPow)

	// B deals damage to A only for mutual fights (CR §701.14), not bites.
	if !e.OneSided {
		dealFightDamage(gs, b, a, bPow)
	}

	kind := "fight"
	if e.OneSided {
		kind = "bite"
	}
	gs.LogEvent(Event{
		Kind:   kind,
		Source: sourceName(src),
		Details: map[string]interface{}{
			"a":      a.Card.DisplayName(),
			"b":      b.Card.DisplayName(),
			"a_pow":  aPow,
			"b_pow":  bPow,
			"mutual": !e.OneSided,
		},
	})
}

// biteHitsPlayers reports whether a bite's recipient can be a player
// ("any target", "target player or planeswalker", "each opponent").
func biteHitsPlayers(b gameast.Filter) bool {
	return isPlayerFilter(b) || isAnyTargetShape(b)
}

// resolveBiteToPlayers resolves "it deals damage equal to its power to
// target player or planeswalker / each opponent / any target". The damage
// source is the bite's subject; in a death trigger that is the creature
// that died ("whenever another creature you control dies, it deals damage
// equal to its power ..." -- Stalking Vengeance), read with its last known
// power, not the trigger's bearer.
func resolveBiteToPlayers(gs *GameState, src *Permanent, e *gameast.Fight) {
	var a *Permanent
	if isPronounBase(e.A.Base) {
		if ep := resolvingTriggerEventObject(gs); ep != nil && ep.Card != nil {
			a = ep
		}
	}
	if a == nil {
		if ts := PickTarget(gs, src, e.A); len(ts) > 0 {
			a = ts[0].Permanent
		}
	}
	if a == nil {
		return
	}
	pow := gs.PowerOf(a)
	if pow <= 0 {
		return
	}
	for _, t := range PickTargetHarmful(gs, src, e.B) {
		if t.Kind == TargetKindPermanent && t.Permanent == a {
			continue
		}
		dealt := applyDamage(gs, a, t, pow)
		if dealt <= 0 {
			continue
		}
		if t.Kind == TargetKindPermanent && t.Permanent != nil && keywordActive(gs, a, "deathtouch") {
			if t.Permanent.Flags == nil {
				t.Permanent.Flags = map[string]int{}
			}
			t.Permanent.Flags["deathtouch_damaged"] = 1
		}
		if keywordActive(gs, a, "lifelink") {
			GainLife(gs, a.Controller, dealt, a.Card.DisplayName())
		}
	}
	gs.LogEvent(Event{
		Kind:   "bite",
		Source: sourceName(src),
		Details: map[string]interface{}{
			"a":     a.Card.DisplayName(),
			"a_pow": pow,
		},
	})
}

// FightPermanents makes a and b fight (CR §701.14a): each deals damage equal
// to its effective power to the other, simultaneously (both powers are read
// before any damage), through the canonical noncombat-damage path with
// deathtouch and lifelink. Per-card handlers that resolve a fight outside
// the AST Fight effect must use this rather than marking damage by hand.
func FightPermanents(gs *GameState, a, b *Permanent, src *Permanent) {
	if gs == nil || a == nil || b == nil {
		return
	}
	aPow := gs.PowerOf(a)
	bPow := gs.PowerOf(b)
	dealFightDamage(gs, a, b, aPow)
	dealFightDamage(gs, b, a, bPow)
	gs.LogEvent(Event{
		Kind:   "fight",
		Source: sourceName(src),
		Details: map[string]interface{}{
			"a":      a.Card.DisplayName(),
			"b":      b.Card.DisplayName(),
			"a_pow":  aPow,
			"b_pow":  bPow,
			"mutual": true,
		},
	})
}

// dealFightDamage applies one direction of a fight/bite: `source` deals `pow`
// noncombat damage to `target`. Routes through applyDamage (replacement,
// prevention, MarkedDamage, deals-damage triggers) and applies the source's
// deathtouch (§702.2 — any nonzero damage is lethal, flagged for §704.5h SBA)
// and lifelink (§702.15 — controller gains that much life). 0-power deals
// nothing (CR-legal no-op).
func dealFightDamage(gs *GameState, source, target *Permanent, pow int) {
	if gs == nil || source == nil || target == nil || pow <= 0 {
		return
	}
	// Key both riders off what was ACTUALLY dealt, matching combat
	// (combat.go gates deathtouch on `amount > 0` and lifelinks the real
	// amount). Keying off `pow` over-gains life when fight damage is
	// prevented or replaced, under-gains under a damage doubler such as
	// Furnace of Rath, and marks a target deathtouched that took no
	// damage at all — a false kill once it has other marked damage.
	dealt := applyDamage(gs, source, Target{Kind: TargetKindPermanent, Permanent: target}, pow)
	if dealt <= 0 {
		return
	}
	// r84 — layer-aware. Combat already reads these through keywordActive
	// (r70); fight/bite did not, so a §613-granted deathtouch or lifelink
	// was live in combat and inert in a fight, and a Humbled creature kept
	// both. Same keyword, same rule, two answers depending on how the
	// damage was dealt.
	if keywordActive(gs, source, "deathtouch") {
		if target.Flags == nil {
			target.Flags = map[string]int{}
		}
		target.Flags["deathtouch_damaged"] = 1
	}
	if keywordActive(gs, source, "lifelink") {
		GainLife(gs, source.Controller, dealt, source.Card.DisplayName())
	}
}

// -----------------------------------------------------------------------------
// Tokens / buffs / counters
// -----------------------------------------------------------------------------

func resolveCreateToken(gs *GameState, src *Permanent, e *gameast.CreateToken) {
	count, resolvedCount := evalNumber(gs, src, &e.Count)
	if count <= 0 {
		// A counted amount ("create X tokens, where X is the number of
		// opponents who control more lands than you") that counts zero
		// creates nothing; the 1-token default is for amounts the parser
		// left unreadable.
		if resolvedCount && isCountedAmount(&e.Count) {
			return
		}
		count = 1
	}
	controller := 0
	if src != nil {
		controller = src.Controller
	}

	// §707.10f: "create a token that's a copy of [target]"
	if e.IsCopyOf != nil {
		resolveCreateTokenCopy(gs, src, e, controller, count)
		return
	}

	// "Populate" exports as CreateToken{types: [copy_token]} (the
	// exporter's populate rule). Minted literally it was a blank 0/0
	// "copy_token" (tape r6 g502: Muster the Departed). Populate it: a
	// copy of a creature token you control (CR 701.36).
	if e.PT == nil && len(e.Types) == 1 && strings.EqualFold(strings.TrimSpace(e.Types[0]), "copy_token") {
		for i := 0; i < count; i++ {
			resolveModificationEffect(gs, src, &gameast.ModificationEffect{ModKind: "populate"})
		}
		return
	}

	// A predefined artifact token ("create a Treasure token", and the
	// choice "create a Food token or a Treasure token" — Tireless
	// Provisioner) is minted as that token, with its type line and
	// built-in ability. The generic path below made a typeless
	// "treasure Token" / "food token or a treasure Token" (tape r5 g405).
	if kind, ok := createTokenPredefinedKind(e); ok {
		mintResidualPredefined(gs, src, controller, &residualTokenSpec{predefined: kind, tapped: e.Tapped}, count)
		return
	}

	pow, tough := 0, 0
	if e.PT != nil {
		pow = e.PT[0]
		tough = e.PT[1]
	}
	// The parser leaves a token's colour words among its types when they
	// are not in the separate colour field ("create a 2/2 black Zombie
	// creature token" -> types [black zombie], ~760 corpus nodes). Move
	// them to the token's colours; "and" is the leftover joiner of a
	// two-colour token ("green and white Citizen").
	colorWords := append([]string{}, e.Color...)
	types := make([]string, 0, len(e.Types))
	for _, t := range e.Types {
		lt := strings.ToLower(strings.TrimSpace(t))
		if _, isColor := tokenColorCodes[lt]; isColor && len(lt) > 1 {
			colorWords = append(colorWords, lt)
			continue
		}
		if lt == "and" || lt == "colorless" {
			continue
		}
		types = append(types, t)
	}
	hasToken := false
	hasCreature := false
	hasVehicle := false
	for _, t := range types {
		switch t {
		case "token":
			hasToken = true
		case "creature":
			hasCreature = true
		case "vehicle":
			hasVehicle = true
		}
	}
	if !hasToken {
		types = append([]string{"token"}, types...)
	}
	// A printed power/toughness means a creature token (the parser drops
	// the word "creature"), including 0/0 tokens that get counters
	// (Gimbal's Gremlins, Fractals): those were made as non-creatures that
	// never died. Vehicle tokens have P/T but are not creatures.
	isArmy := false
	for _, t := range types {
		if strings.HasSuffix(strings.ToLower(t), "army") {
			isArmy = true
		}
	}
	// (A "zombie_army" node is a parsed amass whose N was lost; minting it
	// as a 0/0 creature would only make it die. Left as before.)
	printedPT := e.PT != nil && (pow > 0 || tough > 0 || !isArmy)
	if !hasCreature && !hasVehicle && (printedPT || len(e.Color) > 0) {
		types = append([]string{"creature"}, types...)
	}
	// #1321: a token named after a land card (Mutable Explorer's Mutavault
	// token) is that land, not a typeless token.
	namedTok, isNamedTok := lookupNamedLandToken(types)
	if isNamedTok {
		types = []string{"token", "land"}
	}
	// §614: would_create_token replacement chain.
	baseCount := count
	tokKind := TokenKindNoncreature
	for _, t := range types {
		if strings.EqualFold(t, "creature") {
			tokKind = TokenKindCreature
		}
	}
	if modified, cancelled := FireCreateTokenEventKind(gs, controller, count, src, tokKind); cancelled {
		count = 0
	} else if modified > 0 {
		count = modified
	}
	enablerID := currentMintEnablerID(gs)
	tokenColors := normalizeTokenColors(colorWords)
	mintEvent := TokenMintEvent{
		SourceInstanceID: enablerID,
		SourceName:       sourceName(src),
		TargetSeat:       controller,
		BaseCharacteristics: CopiableCharacteristics{
			Name:      tokenName(types, pow, tough),
			Types:     append([]string(nil), types...),
			Power:     pow,
			Toughness: tough,
			// r179 — CopiableCharacteristics has carried Colors and
			// Keywords since Phase 5 and this record populated neither,
			// so the mint log described a token that did not match the
			// one minted.
			Colors:   append([]string(nil), tokenColors...),
			Keywords: append([]string(nil), e.Keywords...),
		},
		BaseCount:      baseCount,
		FinalCount:     count,
		AtGameTick:     gs.EffectTimestamp,
		EffectsApplied: gs.PendingTokenMintChain,
	}
	gs.PendingTokenMintChain = nil
	beginTokenChainMint(gs)
	defer endTokenChainMint(gs)
	var created []*Permanent
	defer func() { chainRecordCreatedTokens(gs, created) }()
	for i := 0; i < count; i++ {
		// r166 — the wall-clock backstop, INSIDE the per-token loop.
		//
		// Each iteration appends a permanent to the battlefield and then
		// calls FirePermanentETBTriggers, which dispatches per-card
		// triggers by walking EVERY permanent on EVERY battlefield. The
		// tokens join that scan as they are minted, so creating N tokens
		// costs O(N*M) and, once the tokens dominate the board, O(N^2).
		//
		// Measured on production 2026-10-17: two games ran 2199.1s and
		// 1442.7s against a 600s cap, and guards=game_deadline bumped
		// only in the window where each game COMPLETED — 26 and 14
		// minutes past its deadline, with no check site reached in
		// between. Twelve goroutine samples over six minutes then caught
		// a third game pinned on exactly this stack: resolveCreateToken
		// -> FirePermanentETBTriggers -> fireTrigger -> lookupCandidates.
		//
		// DrainStack already checks the deadline (stack.go), and that
		// check is correct — but it runs BETWEEN stack items, and all of
		// this happens inside a SINGLE resolution. One ETB dispatch
		// returns in O(board), so no individual dispatch is slow; the
		// minutes accumulate across ITERATIONS. The loop is therefore
		// where the check belongs.
		//
		// Opt-in, exactly as r161: a game with no armed deadline is
		// unaffected, so tests, paritycheck and the correctness harness
		// keep creating every token. Only a caller that arms one — the
		// live grinder — can trip this.
		if CheckGameDeadline(gs, "token_create") {
			// Keep the mint record honest about what was actually made.
			mintEvent.FinalCount = i
			break
		}
		// §800.4a: the controller can leave the game partway through this
		// loop — a token's ETB trigger trips the per-turn trigger cap, the
		// loop draw ends the game, and CheckEnd removes every seat
		// (HandleSeatElimination ceases what is on the battlefield at that
		// moment). Tokens minted after that went onto the departed seat's
		// battlefield, which the ZoneConservation census skips: "minted
		// and not ceased but is absent from every zone" (prod, Krenko vs
		// Intruder Alarm). FireCreateTokenEvent's own gate only runs once,
		// before the loop.
		if SeatHasLeftGame(gs, controller) {
			mintEvent.FinalCount = i
			break
		}
		card := &Card{
			Name:          tokenName(types, pow, tough),
			Owner:         controller,
			BasePower:     pow,
			BaseToughness: tough,
			Types:         types,
			// r179 — e.Color was read ONLY by the !hasCreature test above,
			// which uses it to decide whether to append the "creature"
			// type, and was never written to the card. Every structured
			// token the engine made was colourless: 805 of 2192 CreateToken
			// nodes across 787 cards carry a printed colour. Colour is not
			// cosmetic here — devotion, tribal-and-colour payoffs,
			// colour-restricted auras and protection/ward all read it.
			Colors: tokenColors,
		}
		// InstanceID Phase 5: every minted token gets a fresh TK ID with
		// EnablerInstanceID = the resolving ability's AB instance. Same
		// chain → all 8 Sai+doubler tokens share enabler; each has its
		// own unique TK seq5.
		if isNamedTok {
			card.Name = namedTok.name
			card.AST = namedTok.ast()
		}
		MintTokenInstanceID(gs, card, "", enablerID)
		if card.InstanceID != "" {
			mintEvent.MintedTokenIDs = append(mintEvent.MintedTokenIDs, card.InstanceID)
		}
		isCreature := false
		for _, t := range types {
			if t == "creature" {
				isCreature = true
				break
			}
		}
		p := &Permanent{
			Card:          card,
			Owner:         card.Owner,
			Controller:    controller,
			Tapped:        e.Tapped,
			SummoningSick: isCreature,
			Timestamp:     gs.NextTimestamp(),
			Counters:      map[string]int{},
			Flags:         map[string]int{},
		}
		// r179 — e.Keywords was never read at all, so a token printed
		// with flying did not fly. Applied BEFORE the replacement
		// registration and the ETB cascade, because both can read the
		// token's keywords (a flier entering is a different event to a
		// ground creature entering) and a keyword applied afterwards
		// would be invisible to them.
		if len(e.Keywords) > 0 {
			SetKeywordFlags(gs, p, e.Keywords...)
		}
		// "... Shapeshifter creature token with changeling" exports
		// keywords: [] (Irregular Cohort, Black Market Connections), so the
		// token wasn't every creature type (tape r14 g1305).
		if resolvingTextHasTokenChangeling(gs, src) {
			SetKeywordFlags(gs, p, "changeling")
		}
		gs.Seats[controller].Battlefield = append(gs.Seats[controller].Battlefield, p)
		created = append(created, p)
		RegisterReplacementsForPermanent(gs, p)
		FirePermanentETBTriggers(gs, p)
	}
	if count > 0 || len(mintEvent.MintedTokenIDs) > 0 {
		RecordTokenMintEvent(gs, mintEvent)
	}
	// Fire token_created trigger for cards like Chatterfang that care about
	// token creation events. Re-entrancy guard prevents infinite loops when
	// a token_created handler itself creates tokens.
	if count > 0 && (gs.Flags == nil || gs.Flags["in_token_trigger"] == 0) {
		if gs.Flags == nil {
			gs.Flags = map[string]int{}
		}
		gs.Flags["in_token_trigger"] = 1
		FireCardTrigger(gs, "token_created", map[string]interface{}{
			"controller_seat": controller,
			"count":           count,
			"types":           types,
			"source":          sourceName(src),
		})
		gs.Flags["in_token_trigger"] = 0
	}
	if controller >= 0 && controller < len(gs.Seats) && gs.Seats[controller] != nil {
		gs.Seats[controller].Turn.TokensCreated += count
	}
	gs.LogEvent(Event{
		Kind:   "create_token",
		Seat:   controller,
		Target: controller,
		Source: sourceName(src),
		Amount: count,
		Details: map[string]interface{}{
			"types": types,
			"pt":    [2]int{pow, tough},
		},
	})
}

// resolveCreateTokenCopy handles CreateToken with IsCopyOf set (§707.10f).
// Finds the copy source via PickTarget, deep-copies its card, adds token
// type, and fires the full ETB cascade.
func resolveCreateTokenCopy(gs *GameState, src *Permanent, e *gameast.CreateToken, controller, count int) {
	targets := PickTarget(gs, src, *e.IsCopyOf)
	var copySource *Permanent
	for _, t := range targets {
		if t.Kind == TargetKindPermanent && t.Permanent != nil {
			copySource = t.Permanent
			break
		}
	}
	// A targeted copy ("a copy of target artifact token you control") with
	// no legal target copies nothing: the fallback scan below ignored the
	// filter's type and controller, so Worldwalker Helm copied an
	// opponent's Zombie token (tape r9 g804).
	if copySource == nil && !e.IsCopyOf.Targeted {
		// Fallback: scan for a permanent on the battlefield, but only one
		// the copy filter accepts. It used to take ANY permanent, so
		// Worldwalker Helm's "copy of target artifact token you control"
		// copied Sol Ring when there was no artifact token (tape r6 g505).
		for _, s := range gs.Seats {
			if s == nil {
				continue
			}
			for _, p := range s.Battlefield {
				if p == nil || (src != nil && p == src) {
					continue
				}
				if filterHasExtra(*e.IsCopyOf, "token") && !p.IsToken() {
					continue
				}
				// "a copy of a creature they control" (Zndrsplt's
				// Judgment): the fallback honours the filter's type and
				// controller too; with no match it copies nothing.
				if plainCopyBase(e.IsCopyOf.Base) && (!matchesPermanentIn(gs, *e.IsCopyOf, p) || !matchesControl(*e.IsCopyOf, p.Controller, controller)) {
					continue
				}
				copySource = p
				break
			}
			if copySource != nil {
				break
			}
		}
	}
	if copySource == nil {
		gs.LogEvent(Event{
			Kind:    "create_token_copy",
			Seat:    controller,
			Source:  sourceName(src),
			Details: map[string]interface{}{"copy": "no_target"},
		})
		return
	}
	baseCount := count
	copyKind := TokenKindNoncreature
	if copySource.IsCreature() {
		copyKind = TokenKindCreature
	}
	if modified, cancelled := FireCreateTokenEventKind(gs, controller, count, src, copyKind); cancelled {
		count = 0
	} else if modified > 0 {
		count = modified
	}
	enablerID := currentMintEnablerID(gs)
	mintEvent := TokenMintEvent{
		SourceInstanceID: enablerID,
		SourceName:       sourceName(src),
		TargetSeat:       controller,
		BaseCount:        baseCount,
		FinalCount:       count,
		AtGameTick:       gs.EffectTimestamp,
		EffectsApplied:   gs.PendingTokenMintChain,
	}
	gs.PendingTokenMintChain = nil
	if copySource.Card != nil {
		mintEvent.BaseCharacteristics = CopiableCharacteristics{
			Name:             copySource.Card.DisplayName(),
			Types:            append([]string(nil), copySource.Card.Types...),
			Colors:           append([]string(nil), copySource.Card.Colors...),
			SourceInstanceID: copySource.Card.InstanceID,
		}
	}
	beginTokenChainMint(gs)
	defer endTokenChainMint(gs)
	var made []*Permanent
	for i := 0; i < count; i++ {
		// §800.4a: stop if the controller left the game mid-loop (see
		// resolveCreateToken).
		if SeatHasLeftGame(gs, controller) {
			break
		}
		// The per-turn token-copy cap (runaway_budget.go) bounds a copy
		// loop here too: Kiki-Jiki with Deceiver Exarch untapping it made
		// copies without limit (only CopyPermanent counted them).
		if noteCopyToken(gs) {
			break
		}
		// InstanceID Phase 5: MintTokenAsCopyOf DeepCopys + clears the
		// inherited InstanceID + mints a fresh TK ID. Closes the same-
		// InstanceID duplication leak that drove fabrication detection
		// in PR #755's gated 25k strict-census run.
		card := MintTokenAsCopyOf(gs, copySource.Card, controller, enablerID)
		if card == nil {
			continue
		}
		if card.InstanceID != "" {
			mintEvent.MintedTokenIDs = append(mintEvent.MintedTokenIDs, card.InstanceID)
		}
		// "… except it's an artifact in addition to its other types"
		// (Molten Duplication): the exception is part of the copy's
		// copiable values (CR 707.9b).
		for _, t := range e.Types {
			if t = strings.ToLower(strings.TrimSpace(t)); t != "" && !cardHasTypeWord(card, t) {
				card.Types = append(card.Types, t)
			}
		}
		p := &Permanent{
			Card:          card,
			Owner:         card.Owner,
			Controller:    controller,
			Tapped:        e.Tapped,
			SummoningSick: true,
			Timestamp:     gs.NextTimestamp(),
			Counters:      map[string]int{},
			Flags:         map[string]int{},
			// Phase 5: stamp the source the token is a copy of so audits
			// + invariant checks can walk the lineage.
			CopiedTargetInstanceID: mintEvent.BaseCharacteristics.SourceInstanceID,
		}
		// "… except it has haste" / "That token gains haste" (astload
		// copy_haste.go, haste_rider.go): the copy's added keywords, before
		// the replacement registration and ETB cascade read them.
		if len(e.Keywords) > 0 {
			SetKeywordFlags(gs, p, e.Keywords...)
		}
		gs.Seats[controller].Battlefield = append(gs.Seats[controller].Battlefield, p)
		RegisterReplacementsForPermanent(gs, p)
		FirePermanentETBTriggers(gs, p)
		made = append(made, p)
	}
	// "Sacrifice it / Exile that token at the beginning of the next end
	// step" names these tokens (delayed_rider.go).
	chainRecordCreatedTokens(gs, made)
	if count > 0 || len(mintEvent.MintedTokenIDs) > 0 {
		RecordTokenMintEvent(gs, mintEvent)
	}
	// Fire token_created trigger for token copies too (same re-entrancy guard).
	if count > 0 && (gs.Flags == nil || gs.Flags["in_token_trigger"] == 0) {
		if gs.Flags == nil {
			gs.Flags = map[string]int{}
		}
		gs.Flags["in_token_trigger"] = 1
		copyTypes := []string{"token"}
		if copySource.Card != nil {
			copyTypes = copySource.Card.Types
		}
		FireCardTrigger(gs, "token_created", map[string]interface{}{
			"controller_seat": controller,
			"count":           count,
			"types":           copyTypes,
			"source":          sourceName(src),
		})
		gs.Flags["in_token_trigger"] = 0
	}
	gs.LogEvent(Event{
		Kind:   "create_token_copy",
		Seat:   controller,
		Source: sourceName(src),
		Amount: count,
		Details: map[string]interface{}{
			"copy_of": copySource.Card.DisplayName(),
			"rule":    "707",
		},
	})
}

func tokenName(types []string, pow, tough int) string {
	// A token's name is its subtypes plus "Token" ("Construct Token",
	// "Human Soldier Token"); card types, supertypes and colors are not
	// part of it. Joining every type word made names like "token artifact
	// creature construct Token" (lane 17).
	var words []string
	for _, t := range types {
		w := strings.ToLower(strings.TrimSpace(t))
		if w == "" || tokenNameSkipWords[w] {
			continue
		}
		words = append(words, w)
	}
	if len(words) == 0 {
		return "Token"
	}
	return capitalizeWords(strings.Join(words, " ")) + " Token"
}

// tokenNameSkipWords are the type-line words that aren't subtypes.
var tokenNameSkipWords = map[string]bool{
	"token": true, "artifact": true, "creature": true, "enchantment": true, "land": true,
	"planeswalker": true, "battle": true, "instant": true, "sorcery": true, "kindred": true,
	"tribal": true, "legendary": true, "snow": true, "basic": true, "world": true,
	"white": true, "blue": true, "black": true, "red": true, "green": true, "colorless": true,
}

func resolveBuff(gs *GameState, src *Permanent, e *gameast.Buff) {
	targets := PickTarget(gs, src, e.Target)
	if _, ok := nonSubtypeMassFilter(e.Target); len(targets) == 0 && ok {
		return
	}
	// A targeted creature buff with no legal creature does nothing; the
	// source is not a stand-in target unless it is itself a creature
	// (tape r7 g603: Rhonas's Monument, "target creature you control gets
	// +2/+2", buffed the Monument when its controller had no creature).
	if len(targets) == 0 && src != nil && e.Target.Targeted &&
		strings.EqualFold(strings.TrimSpace(e.Target.Base), "creature") && !src.IsCreature() {
		return
	}
	// Fallback: if no target found, apply to source permanent (self-buff).
	if len(targets) == 0 && src != nil {
		targets = []Target{{Kind: TargetKindPermanent, Permanent: src, Seat: src.Controller}}
	}
	// If targets are all players (not permanents), fall back to an
	// opponent creature or source permanent. Cards like Dark Salvation
	// have player-targeted buff due to parser limitations — the actual
	// oracle targets a creature.
	allPlayers := true
	for _, t := range targets {
		if t.Kind == TargetKindPermanent {
			allPlayers = false
			break
		}
	}
	if allPlayers && src != nil {
		// Try to find an opponent creature to debuff.
		for _, opp := range gs.Opponents(src.Controller) {
			for _, p := range gs.Seats[opp].Battlefield {
				if p != nil && p.IsCreature() {
					targets = []Target{{Kind: TargetKindPermanent, Permanent: p, Seat: p.Controller}}
					allPlayers = false
					break
				}
			}
			if !allPlayers {
				break
			}
		}
		if allPlayers {
			targets = []Target{{Kind: TargetKindPermanent, Permanent: src, Seat: src.Controller}}
		}
	}
	duration := e.Duration
	if duration == "" {
		duration = "until_end_of_turn"
	}
	// "gets +X/+X" (#1292): X is determined once, as the buff resolves.
	power, toughness := e.Power, e.Toughness
	if e.X != nil && (e.PowerX != 0 || e.ToughnessX != 0) {
		if x, ok := evalNumber(gs, src, e.X); ok {
			power += e.PowerX * x
			toughness += e.ToughnessX * x
		}
	}
	ts := gs.NextTimestamp()
	applied := false
	for _, t := range targets {
		if t.Kind != TargetKindPermanent || t.Permanent == nil {
			continue
		}
		t.Permanent.Modifications = append(t.Permanent.Modifications, Modification{
			Power:     power,
			Toughness: toughness,
			Duration:  duration,
			Timestamp: ts,
		})
		applied = true
		gs.LogEvent(Event{
			Kind:   "buff",
			Source: sourceName(src),
			Amount: power,
			Details: map[string]interface{}{
				"target_card": t.Permanent.Card.DisplayName(),
				"power":       power,
				"toughness":   toughness,
				"duration":    duration,
			},
		})
	}
	// Modifications change P/T — invalidate the characteristics cache
	// so subsequent SBA checks see the updated toughness (§704.5f).
	if applied {
		gs.InvalidateCharacteristicsCache()
	}
}

func resolveGrantAbility(gs *GameState, src *Permanent, e *gameast.GrantAbility) {
	// "Goad target creature" / "goad it" exported as a granted "goad"
	// keyword (Vengeful Ancestor, Maeve, Laser Screwdriver, Jeering
	// Homunculus, Karazikar + 14): goad is a keyword ACTION (CR 701.15),
	// not an ability the creature has, so appending "goad" to its granted
	// abilities goaded nothing.
	if strings.EqualFold(strings.TrimSpace(e.AbilityName), "goad") {
		resolveGrantGoad(gs, src, e)
		return
	}
	targets := PickTarget(gs, src, e.Target)
	// As in resolveBuff: a targeted creature grant with no legal creature
	// does nothing rather than land on a noncreature source.
	if len(targets) == 0 && src != nil && e.Target.Targeted &&
		strings.EqualFold(strings.TrimSpace(e.Target.Base), "creature") && !src.IsCreature() {
		return
	}
	// Fallback: if no target found, grant to source permanent (self-grant).
	if len(targets) == 0 && src != nil {
		targets = []Target{{Kind: TargetKindPermanent, Permanent: src, Seat: src.Controller}}
	}
	// If targets are players (not permanents), fall back to source
	// permanent. Cards like Domineering Will have player-targeted
	// grant_ability due to parser limitations.
	allPlayers := true
	for _, t := range targets {
		if t.Kind == TargetKindPermanent {
			allPlayers = false
			break
		}
	}
	if allPlayers && src != nil {
		targets = []Target{{Kind: TargetKindPermanent, Permanent: src, Seat: src.Controller}}
	}
	for _, t := range targets {
		if t.Kind != TargetKindPermanent || t.Permanent == nil {
			continue
		}
		ability := e.AbilityName
		// "protection from the color of your choice" (Mother of Runes,
		// Giver of Runes): the colour is named as the ability resolves.
		if low := strings.ToLower(ability); strings.Contains(low, "the color of your choice") {
			var card *Card
			if src != nil {
				card = src.Card
			}
			color := chooseProtectionColor(gs, controllerSeat(src), card, t.Permanent)
			ability = strings.Replace(low, "the color of your choice", colorWordOf[color], 1)
		}
		t.Permanent.GrantedAbilities = append(t.Permanent.GrantedAbilities, ability)
		// A granted keyword changes what the layer-aware keyword query
		// (gs.HasKeywordOf, which combat reads) answers; without this the
		// cached characteristics kept answering "no double strike" after
		// Rafiq's grant resolved, until some unrelated call invalidated.
		gs.InvalidateCharacteristicsCache()
		gs.LogEvent(Event{
			Kind:   "grant_ability",
			Source: sourceName(src),
			Details: map[string]interface{}{
				"target_card": t.Permanent.Card.DisplayName(),
				"ability":     ability,
				"duration":    e.Duration,
			},
		})
	}
}

// resolveGrantGoad goads the creature(s) the grant names. A targeted
// "goad target creature" picks among opponents' creatures (goading your
// own is legal but never wanted); "goad it" keeps its referent.
func resolveGrantGoad(gs *GameState, src *Permanent, e *gameast.GrantAbility) {
	f := e.Target
	if f.Targeted && !f.YouControl {
		f.OpponentControls = true
	}
	for _, t := range PickTargetHarmful(gs, src, f) {
		if t.Kind != TargetKindPermanent || t.Permanent == nil || t.Permanent == src {
			continue
		}
		GoadCreature(gs, controllerSeat(src), t.Permanent)
		gs.LogEvent(Event{
			Kind:   "goad",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"target_card": t.Permanent.Card.DisplayName(),
			},
		})
	}
}

func resolveCounterMod(gs *GameState, src *Permanent, e *gameast.CounterMod) {
	var announced *StackItem
	if n := len(gs.resolvingItems); n > 0 {
		item := gs.resolvingItems[n-1]
		if hasCreatureCounterTargets(item) && item.Effect == e {
			announced = item
			if src != nil && src.Controller != item.Controller {
				source := *src
				source.Controller = item.Controller
				src = &source
			}
		}
	}
	count, _ := evalNumber(gs, src, &e.Count)
	if count <= 0 {
		count = 1
	}
	op := e.Op
	if op == "" {
		op = "put"
	}
	if op == "proliferate" {
		seat := controllerSeat(src)
		placed, _ := resolveProliferate(gs, seat)
		reportEffectOutcome(gs, placed > 0)
		return
	}
	targetFilter := e.Target
	if op == "distribute" {
		// CR §701 "distribute N counters among one or more targets":
		// the verbose target bases the parser emits for these
		// ("one, two, or three target creatures", "up to three target
		// creatures", "any number of target creatures you control", …)
		// are not understood by PickTarget — it returns nothing and the
		// self-fallback below would then apply the counters to the
		// SOURCE. For a dies-distribute (Shambling Swarm) the source has
		// already left the battlefield, so that fallback is a silent
		// no-op (PROGRESSION r63). Recover a plain creature filter from
		// the verbose base so a real on-battlefield creature is picked.
		if nf, ok := simplifyDistributeCreatureFilter(e.Target); ok {
			targetFilter = nf
		}
	}
	var targets []Target
	if announced != nil {
		// An empty announced choice is valid and does nothing.
		targets = announced.Targets
	} else {
		targets = PickTarget(gs, src, targetFilter)
		// Keep the existing self-counter fallback for the lazy resolution
		// path, but not for a filter that names every matching permanent
		// ("each other Human you control" — Thalia's Lieutenant with no
		// other Humans put the counter on itself, tape r5 g401).
		if len(targets) == 0 && src != nil && permanentOnBattlefield(gs, src) &&
			!counterFilterExcludesSelfFallback(targetFilter) && !filterHasExtra(targetFilter, "move_from_self") {
			targets = []Target{{Kind: TargetKindPermanent, Permanent: src, Seat: src.Controller}}
		}
		// "Remove a <kind> counter from target creature" (Woeleecher,
		// Decimator Beetle): a target with no such counter makes the
		// ability do nothing; pick one that has it (counter_move_remove.go).
		if op == "remove" && targetFilter.Targeted {
			targets = preferCounterHolder(gs, src, targetFilter, e.CounterKind, targets)
		}
		// "Move a counter from this artifact onto target creature": onto
		// another permanent, the controller's own first.
		if op == "move" && filterHasExtra(targetFilter, "move_from_self") {
			targets = moveFromSelfTargets(gs, src, targetFilter, targets)
		}
	}
	if op == "distribute" {
		// The SPLIT is a player choice (§601.2d); greedy concentrates
		// the full count on the first picked target. Mapping to a
		// single "put" routes the §614 replacement chain (Hardened
		// Scales, Doubling Season) identically. Pre-fix this op fell
		// through the switch entirely — Ajani, Mentor of Heroes' +1,
		// Armament Corps, Dueling Coach and ~28 more distribute
		// effects were silent no-ops (r63 OUTCOME phase-5 audit,
		// 31-card cluster).
		op = "put"
		if len(targets) > 1 {
			targets = targets[:1]
		}
	}
	// Check if this is a player-targeted counter type (poison, rad, energy, experience).
	// These go on players, not permanents — §122 (poison), Fallout (rad).
	isPlayerCounter := e.CounterKind == "poison" || e.CounterKind == "rad" ||
		e.CounterKind == "energy" || e.CounterKind == "experience"

	// r179 — success channel. "Remove a +1/+1 counter from it. If you
	// do, ..." (Woeleecher, Clockwork Hydra, Noosegraf Mob, Thought
	// Gorger, Exemplar of Strength, Fishing Pole). Success is the
	// OBSERVED counter delta, so a remove with no counters present, a
	// cancelled §614 put, and the MVP no-op "move" arm all report
	// FAILURE rather than granting the rider for free.
	anyCounterChanged := false
	for _, t := range targets {
		// Handle player-targeted counters (poison, rad, energy, experience).
		if t.Kind == TargetKindSeat && isPlayerCounter {
			seat := t.Seat
			if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
				continue
			}
			switch e.CounterKind {
			case "poison":
				gs.Seats[seat].PoisonCounters += count
			case "rad":
				if gs.Seats[seat].Flags == nil {
					gs.Seats[seat].Flags = map[string]int{}
				}
				gs.Seats[seat].Flags["rad_counters"] += count
			case "energy":
				if gs.Seats[seat].Flags == nil {
					gs.Seats[seat].Flags = map[string]int{}
				}
				gs.Seats[seat].Flags["energy_counters"] += count
			case "experience":
				if gs.Seats[seat].Flags == nil {
					gs.Seats[seat].Flags = map[string]int{}
				}
				gs.Seats[seat].Flags["experience_counters"] += count
			}
			gs.LogEvent(Event{
				Kind:   "counter_mod",
				Seat:   controllerSeat(src),
				Target: seat,
				Source: sourceName(src),
				Amount: count,
				Details: map[string]interface{}{
					"op":           op,
					"counter_kind": e.CounterKind,
					"on_player":    true,
				},
			})
			anyCounterChanged = true
			continue
		}

		if t.Kind != TargetKindPermanent || t.Permanent == nil {
			continue
		}
		effectiveCount := count
		beforeCount := 0
		if t.Permanent.Counters != nil {
			beforeCount = t.Permanent.Counters[e.CounterKind]
		}
		switch op {
		case "put":
			// §614: would_put_counter replacement chain — Hardened Scales
			// adds +1, Doubling Season doubles (order matters — see
			// replacement_test.go APNAP cases).
			modified, cancelled := FirePutCounterEvent(gs, t.Permanent, e.CounterKind, count, src)
			if cancelled || modified <= 0 {
				continue
			}
			effectiveCount = modified
			t.Permanent.AddCounter(e.CounterKind, modified)
		case "remove":
			t.Permanent.AddCounter(e.CounterKind, -count)
		case "double":
			if t.Permanent.Counters != nil {
				t.Permanent.AddCounter(e.CounterKind, t.Permanent.Counters[e.CounterKind])
			}
		case "move":
			// "Move a counter from this <permanent> onto target …"
			// (astload counter_target_base.go tags it move_from_self):
			// removed from the source, put onto the target (CR 122.5).
			// Other move shapes still need a second object and stay a
			// no-op.
			if filterHasExtra(targetFilter, "move_from_self") && t.Permanent != src {
				if moved := moveCounterFromSource(gs, src, t.Permanent, e.CounterKind, count); moved > 0 {
					effectiveCount = moved
				}
			}
		}
		afterCount := 0
		if t.Permanent.Counters != nil {
			afterCount = t.Permanent.Counters[e.CounterKind]
		}
		if afterCount != beforeCount {
			anyCounterChanged = true
		}
		// §613.4c / Phase 8: counter mutations change the post-pass
		// P/T, so any cached Characteristics for this permanent is
		// now stale. The cheap global-epoch invalidation is correct
		// regardless of which counter kind we touched.
		gs.InvalidateCharacteristicsCache()
		gs.LogEvent(Event{
			Kind:   "counter_mod",
			Source: sourceName(src),
			Amount: effectiveCount,
			Details: map[string]interface{}{
				"target_card":  t.Permanent.Card.DisplayName(),
				"op":           op,
				"counter_kind": e.CounterKind,
			},
		})
		if op == "put" && effectiveCount > 0 {
			FireCardTrigger(gs, "counter_placed", map[string]interface{}{
				"target_perm":  t.Permanent,
				"target_seat":  t.Permanent.Controller,
				"counter_kind": e.CounterKind,
				"amount":       effectiveCount,
				"source_card":  sourceName(src),
				"source_seat":  controllerSeat(src),
			})
		}
	}
	// r179 report-last: after counter_placed triggers have unwound.
	reportEffectOutcome(gs, anyCounterChanged)
}

// -----------------------------------------------------------------------------
// Mana + library operations
// -----------------------------------------------------------------------------

func resolveAddMana(gs *GameState, src *Permanent, e *gameast.AddMana) {
	if src == nil {
		return
	}
	// "One mana of any color that a land an opponent controls could
	// produce" (Fellwar Stone, Quirion Explorer, Incubation Druid; tape r16).
	if len(e.Pool) == 0 && e.AnyColorCount > 0 && couldProduceAddMana(gs, src, e.AnyColorCount) {
		return
	}
	// Tape r14 (Noble Hierarch, Scorned Villager, Llanowar Elves): every
	// symbol was added as one mana of ANY colour, so a dork that makes {G}
	// paid for any pip. Each symbol now adds its own colour ({C} included;
	// a generic {2} is colorless mana); only "one mana of any color" and a
	// hybrid symbol stay wildcards.
	if len(e.Pool) > 0 {
		seat := gs.Seats[src.Controller]
		name := sourceName(src)
		for _, sym := range e.Pool {
			switch {
			case len(sym.Color) == 1:
				AddMana(gs, seat, strings.ToUpper(sym.Color[0]), 1, name)
			case len(sym.Color) > 1:
				AddMana(gs, seat, "any", 1, name)
			case sym.Generic > 0:
				AddMana(gs, seat, "C", sym.Generic, name)
			default:
				AddMana(gs, seat, "any", 1, name)
			}
		}
		if e.AnyColorCount > 0 {
			AddMana(gs, seat, "any", e.AnyColorCount, name)
		}
		return
	}
	count := e.AnyColorCount
	if count <= 0 {
		// Scaling mana sources (e.g. "add X mana where X is the number
		// of Elves") have empty Pool and 0 AnyColorCount — the parser
		// couldn't structure the amount. Fall back to gs.Flags["x"]
		// (pre-set by callers or Goldilocks to a reasonable default)
		// so the effect still produces observable mana.
		if gs.Flags != nil {
			if x, ok := gs.Flags["x"]; ok && x > 0 {
				count = x
			}
		}
		if count <= 0 {
			return
		}
	}
	// Route through the canonical AddMana chokepoint (legality-validator
	// r62 finding #4): the pre-r62 direct `ManaPool += count` +
	// SyncManaAfterAdd pair bypassed the single entry point any future
	// mana-replacement effect will hook. Bucket-identical change: the old
	// SyncManaAfterAdd credited the delta as Any-color mana, and so does
	// AddMana with color "any" (per-symbol AST colors remain the Phase 6
	// follow-up — this change is routing-only). AddMana logs the add_mana
	// event (Seat is what hat consumers read) and credits the validator's
	// in-window observation, replacing both the hand-rolled event and the
	// direct NoteManaAdd stopgap.
	AddMana(gs, gs.Seats[src.Controller], "any", count, sourceName(src))
}

func resolveTutor(gs *GameState, src *Permanent, e *gameast.Tutor) {
	if src == nil {
		return
	}
	seat := src.Controller
	// "Put one of them into your hand and the rest ..." after a look or
	// reveal (tutor_from_revealed.go).
	if resolveTutorFromRevealed(gs, seat, e) {
		return
	}
	// Delegate to the generic AST-driven tutor resolver which handles:
	// - Full filter matching (type, subtype, color, CMC, extras)
	// - Opposition Agent interception
	// - Correct shuffle ordering (shuffle-first for top-of-library)
	// - "up to N" and "all" quantifiers
	// - Hat-driven card selection (highest CMC for greedy baseline)
	ResolveTutorGeneric(gs, seat, e)
}

// oppositionAgentControlsSeat returns the seat index of the Opposition
// Agent controller that would intercept library searches by `searchingSeat`,
// or -1 if no Agent is active. Engine-side consumer of the per_card flag
// (avoids importing per_card to prevent cycles).
func oppositionAgentControlsSeat(gs *GameState, searchingSeat int) int {
	if gs == nil || gs.Flags == nil {
		return -1
	}
	for i := range gs.Seats {
		if i == searchingSeat {
			continue
		}
		if gs.Flags["opposition_agent_seat_"+itoa(i)] > 0 {
			return i
		}
	}
	return -1
}

// NarsetBlocksDraw returns true if an opponent of drawingSeat controls
// a Narset, Parter of Veils AND the seat has already drawn 1+ cards
// this turn. Consults gs.Flags["narset_parter_seat_N"] (set by per_card
// ETB handler) and gs.Flags["draws_this_turn_seat_N"].
func NarsetBlocksDraw(gs *GameState, drawingSeat int) bool {
	if gs == nil || gs.Flags == nil {
		return false
	}
	if gs.Flags["draws_this_turn_seat_"+strconv.Itoa(drawingSeat)] < 1 {
		return false
	}
	for i := range gs.Seats {
		if i == drawingSeat {
			continue
		}
		if gs.Flags["narset_parter_seat_"+strconv.Itoa(i)] > 0 {
			return true
		}
	}
	return false
}

// IncrementDrawCount bumps the per-seat-per-turn draw counter.
func IncrementDrawCount(gs *GameState, seat int) {
	if gs == nil {
		return
	}
	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	gs.Flags["draws_this_turn_seat_"+strconv.Itoa(seat)]++
}

// NecropotenceSkipsDraw returns true if the active seat has a
// Necropotence flag set (skip draw step per oracle text).
func NecropotenceSkipsDraw(gs *GameState, seat int) bool {
	if gs == nil || gs.Flags == nil {
		return false
	}
	return gs.Flags["necropotence_seat_"+strconv.Itoa(seat)] > 0
}

// placeTutoredCard puts a tutored card into the chosen destination.
// Handles "hand" (default), "battlefield" (+ "battlefield_tapped"),
// "graveyard", "top_of_library".
func placeTutoredCard(gs *GameState, seat int, c *Card, dest string) {
	switch dest {
	case "battlefield", "battlefield_tapped":
		tapped := dest == "battlefield_tapped"
		EnsureBattlefieldFrontFace(c)
		// CR 304.4 / 307.1: a tutored instant or sorcery cannot enter
		// the battlefield. Redirect to hand so the tutor still completes.
		if !CardCanEnterBattlefield(c) {
			gs.moveToZone(seat, c, "hand")
			return
		}
		// InstanceID gap-walk: tutor placement may race a non-mint
		// duplicate of the same *Card if an upstream handler already
		// staged a copy.
		EnforceBattlefieldUniqueInstanceID(gs, c, seat)
		p := &Permanent{
			Card:          c,
			Owner:         c.Owner,
			Controller:    seat,
			Tapped:        tapped,
			SummoningSick: true,
			Timestamp:     gs.NextTimestamp(),
			Counters:      map[string]int{},
			Flags:         map[string]int{},
		}
		gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
		RegisterReplacementsForPermanent(gs, p)
		FirePermanentETBTriggers(gs, p)
	case "graveyard":
		gs.moveToZone(seat, c, "graveyard")
	case "top_of_library":
		gs.moveToZone(seat, c, "library_top")
	case "hand", "":
		gs.moveToZone(seat, c, "hand")
	default:
		gs.moveToZone(seat, c, "hand")
	}
}

func resolveReanimate(gs *GameState, src *Permanent, e *gameast.Reanimate) {
	// r179 — success channel. No source, no matching card in the
	// graveyard, or a §304.4/§307.1 refusal all report FAILURE; only an
	// actual battlefield arrival reports success.
	if src == nil {
		reportEffectOutcome(gs, false)
		return
	}
	// "Return it to the battlefield" in a dies trigger (Enduring cycle;
	// reanimate_self_dies.go).
	if resolveReanimateThatThing(gs, src, e) {
		return
	}
	// "return that card to the battlefield under your control" in a death
	// observer (Scythe of the Wretched, Soul Collector, Dread Slaver): the
	// card the trigger saw die (damaged_by.go).
	if resolveReanimateEventCard(gs, src, e) {
		return
	}
	// "Return this card from your graveyard to the battlefield" (Bloodghast,
	// from a graveyard trigger; graveyard_enter_triggers.go): the card
	// itself, if it is still in its owner's graveyard.
	if b := strings.ToLower(e.Query.Base); (b == "self" || b == "this") && src.Card != nil {
		owner := src.Card.Owner
		if owner >= 0 && owner < len(gs.Seats) && gs.Seats[owner] != nil {
			for _, c := range gs.Seats[owner].Graveyard {
				if c == src.Card {
					ok := reanimateFrom(gs, src, owner, src.Controller, c, e.Destination == "battlefield_tapped")
					reportEffectOutcome(gs, ok)
					return
				}
			}
		}
	}
	seat := src.Controller
	// "with mana value X or less" (Rally the Ancestors): bound the filter
	// by this resolution's X (reanimate_those.go).
	e = reanimateBindManaValueX(gs, src, e)
	// How many cards: "all <X> cards" returns every match, "up to N /
	// up to X target <X> cards" returns up to N (Rot Hulk's X is the
	// number of opponents, Marshal's Anthem's the times it was kicked).
	// It used to return only the first match whatever the count (#1468).
	limit := reanimateLimit(gs, src, e.Query)
	var picks []*Card
	for _, c := range gs.Seats[seat].Graveyard {
		if limit >= 0 && len(picks) >= limit {
			break
		}
		if cardMatchesFilter(c, e.Query) {
			picks = append(picks, c)
		}
	}
	// "Return the top creature card of your graveyard" (Shallow Grave,
	// Corpse Dance): the most recently put there, not a choice.
	if filterHasExtra(e.Query, "top_of_graveyard") {
		picks = nil
		gy := gs.Seats[seat].Graveyard
		for i := len(gy) - 1; i >= 0; i-- {
			if cardMatchesFilter(gy[i], e.Query) {
				picks = []*Card{gy[i]}
				break
			}
		}
	}
	// "You may put a land/creature card from your hand onto the
	// battlefield" (Growth Spiral, Through the Breach, Elvish Piper,
	// Quicksilver Amulet, Burgeoning, Uro …): the exporter writes a
	// Reanimate whose filter says "from_hand". The graveyard scan above
	// put a GRAVEYARD card onto the battlefield instead.
	fromHand := filterHasExtra(e.Query, "from_hand")
	if fromHand {
		picks = putFromHandPicks(gs.Seats[seat].Hand, e.Query, limit)
	}
	// "Put target creature card from an opponent's graveyard onto the
	// battlefield under your control" (Gruesome Encore, Ashen Powder,
	// Puppeteer Clique; astload reanimate_opponent_graveyard.go): the
	// best match in any opponent's graveyard.
	if e.FromZone == "opponent_graveyard" {
		var best *Card
		bestSeat := -1
		for _, opp := range gs.Opponents(seat) {
			if opp < 0 || opp >= len(gs.Seats) || gs.Seats[opp] == nil {
				continue
			}
			for _, c := range gs.Seats[opp].Graveyard {
				if cardMatchesFilter(c, e.Query) && (best == nil || c.CMC > best.CMC) {
					best, bestSeat = c, opp
				}
			}
		}
		if best == nil || !reanimateFromZone(gs, src, bestSeat, seat, best, e.Destination == "battlefield_tapped", "graveyard") {
			reportEffectOutcome(gs, false)
			return
		}
		reanimateGrantModifications(gs, seat, best, e)
		reportEffectOutcome(gs, true)
		return
	}
	if len(picks) == 0 {
		reportEffectOutcome(gs, false)
		return
	}
	returned := false
	for _, c := range picks {
		if fromHand {
			if reanimateFromZone(gs, src, seat, seat, c, e.Destination == "battlefield_tapped", "hand") {
				reanimateGrantModifications(gs, seat, c, e)
				returned = true
			}
			continue
		}
		if reanimateOne(gs, src, seat, c, e) {
			returned = true
		}
	}
	// r179 report-last: after ETB triggers have unwound.
	reportEffectOutcome(gs, returned)
}

// reanimateLimit is how many matching cards a Reanimate returns: -1 for
// "all", the evaluated count for "up to N" / "N", else 1.
func reanimateLimit(gs *GameState, src *Permanent, q gameast.Filter) int {
	switch q.Quantifier {
	case "all":
		return -1
	case "up_to_n", "n":
		if q.Count == nil {
			return 1
		}
		n, _ := evalNumber(gs, src, q.Count)
		if n < 0 {
			n = 0
		}
		return n
	}
	return 1
}

// reanimateOne returns one graveyard card to the battlefield under seat's
// control. It reports whether the card arrived.
func reanimateOne(gs *GameState, src *Permanent, seat int, c *Card, e *gameast.Reanimate) bool {
	if !reanimateFrom(gs, src, seat, seat, c, e.Destination == "battlefield_tapped") {
		return false
	}
	reanimateGrantModifications(gs, seat, c, e)
	chainRecordReturned(gs, seat, c)
	return true
}

// putFromHandPicks chooses the hand cards a "put a <type> card from your
// hand onto the battlefield" effect puts: the highest mana value matches
// first (the biggest creature a Sneak Attack effect can cheat in).
func putFromHandPicks(hand []*Card, q gameast.Filter, limit int) []*Card {
	var cands []*Card
	for _, c := range hand {
		if cardMatchesFilter(c, q) {
			cands = append(cands, c)
		}
	}
	sort.SliceStable(cands, func(i, j int) bool { return cands[i].CMC > cands[j].CMC })
	if limit >= 0 && len(cands) > limit {
		cands = cands[:limit]
	}
	return cands
}

// reanimateGrantModifications applies a Reanimate's riders to the card
// that just arrived.
func reanimateGrantModifications(gs *GameState, seat int, c *Card, e *gameast.Reanimate) {
	// "They gain haste until end of turn" (Wake the Past; folded in by
	// astload haste_rider.go). GrantedAbilities are cleared at cleanup.
	for _, m := range e.WithModifications {
		if m != "haste" {
			continue
		}
		for _, p := range gs.Seats[seat].Battlefield {
			if p != nil && p.Card == c {
				p.GrantedAbilities = append(p.GrantedAbilities, "haste")
				gs.InvalidateCharacteristicsCache()
			}
		}
	}
}

// ReanimateCardUnderControl puts card from fromSeat's graveyard onto the
// battlefield under controller's control ("put a creature card from a
// graveyard onto the battlefield under your control" — Extract from
// Darkness). It reports whether the card arrived.
func ReanimateCardUnderControl(gs *GameState, card *Card, fromSeat, controller int, tapped bool, source string) bool {
	if gs == nil || card == nil || fromSeat < 0 || fromSeat >= len(gs.Seats) || controller < 0 || controller >= len(gs.Seats) {
		return false
	}
	src := &Permanent{Card: &Card{Name: source}, Controller: controller, Owner: controller, Flags: map[string]int{}}
	return reanimateFrom(gs, src, fromSeat, controller, card, tapped)
}

func reanimateFrom(gs *GameState, src *Permanent, fromSeat, seat int, c *Card, tapped bool) bool {
	return reanimateFromZone(gs, src, fromSeat, seat, c, tapped, "graveyard")
}

// reanimateFromZone puts card from fromSeat's zone onto the battlefield
// under seat's control.
func reanimateFromZone(gs *GameState, src *Permanent, fromSeat, seat int, c *Card, tapped bool, zone string) bool {
	removeCardFromZone(gs, fromSeat, c, zone)
	EnsureBattlefieldFrontFace(c)
	// CR 304.4 / 307.1: instants and sorceries cannot enter the
	// battlefield. The reanimate query may be unconstrained (e.g.
	// "target card in your graveyard") and pick an instant like
	// Abrupt Decay; refuse the placement and leave the card in its
	// graveyard so the §205 SBA never sees it as a permanent.
	if !CardCanEnterBattlefield(c) {
		gs.moveToZone(fromSeat, c, zone)
		gs.LogEvent(Event{
			Kind:   "reanimate_refused",
			Seat:   seat,
			Source: sourceName(src),
			Details: map[string]interface{}{
				"target_card": c.DisplayName(),
				"reason":      "non_permanent_type",
				"rule":        "304.4",
			},
		})
		return false
	}
	// InstanceID gap-walk: reanimate path may race a per_card handler
	// that already staged a duplicate.
	EnforceBattlefieldUniqueInstanceID(gs, c, seat)
	p := &Permanent{
		Card:          c,
		Controller:    seat,
		Owner:         c.Owner,
		Tapped:        tapped,
		SummoningSick: true,
		Timestamp:     gs.NextTimestamp(),
		Counters:      map[string]int{},
		Flags:         map[string]int{},
	}
	gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
	RegisterReplacementsForPermanent(gs, p)
	FirePermanentETBTriggers(gs, p)
	chainRecordPerms(gs, []*Permanent{p}) // #1290: "that creature deals damage equal to its power"
	gs.LogEvent(Event{
		Kind:   "reanimate",
		Seat:   seat,
		Source: sourceName(src),
		Details: map[string]interface{}{
			"target_card": c.DisplayName(),
		},
	})
	return true
}

func resolveRecurse(gs *GameState, src *Permanent, e *gameast.Recurse) {
	if src == nil {
		return
	}
	// "Return this card from your graveyard to your hand" (Veilborn Ghoul,
	// from a graveyard trigger; graveyard_enter_triggers.go): the card
	// itself, if it is still in its owner's graveyard.
	if b := strings.ToLower(e.Query.Base); (b == "self" || b == "this") && src.Card != nil {
		owner := src.Card.Owner
		if owner >= 0 && owner < len(gs.Seats) && gs.Seats[owner] != nil {
			for _, c := range gs.Seats[owner].Graveyard {
				if c == src.Card {
					dest := e.Destination
					if dest == "" {
						dest = "hand"
					}
					MoveCard(gs, c, owner, "graveyard", dest, "recurse")
					return
				}
			}
		}
	}
	seat := src.Controller
	// "Return up to two target ... cards" returns up to two; "all ..."
	// every match; otherwise one (same count rule as Reanimate).
	limit := reanimateLimit(gs, src, e.Query)
	// "Return another target ... card" (Myr Retriever): the source card
	// itself is not a legal choice (astload recurse_query.go).
	another := filterHasExtra(e.Query, "another")
	var cands []*Card
	for _, c := range gs.Seats[seat].Graveyard {
		if another && c == src.Card {
			continue
		}
		if cardMatchesFilter(c, e.Query) {
			cands = append(cands, c)
		}
	}
	picks := cands
	if limit >= 0 && len(cands) > limit {
		// The controller chooses which cards return (Eternal Witness:
		// "return target card"); the Hat's card chooser picks, else the
		// first in graveyard order.
		picks = cands[:limit]
		if h := gs.Seats[seat].Hat; h != nil {
			if tc, ok := h.(TutorTargetChooser); ok {
				if chosen := chooseCardsFrom(tc.ChooseTutorTargets(gs, seat, cands, limit, e.Query, "hand"), cands, limit); len(chosen) == limit {
					picks = chosen
				}
			}
		}
	}
	dest := e.Destination
	if dest == "" {
		dest = "hand"
	}
	for _, c := range picks {
		MoveCard(gs, c, seat, "graveyard", dest, "recurse")
	}
}

func resolveShuffle(gs *GameState, src *Permanent, e *gameast.Shuffle) {
	// "Shuffle Black Sun's Zenith into its owner's library." — the
	// resolving instant or sorcery itself: it goes to its owner's library
	// (shuffled) as it finishes resolving, instead of the graveyard.
	if normalizeBase(e.Target.Base) == "self" && markResolvingSpellShuffled(gs, src) {
		return
	}
	targets := PickTarget(gs, src, e.Target)
	if len(targets) == 0 && src != nil {
		targets = []Target{{Kind: TargetKindSeat, Seat: src.Controller}}
	}
	for _, t := range targets {
		seat, ok := seatFromTarget(t)
		if !ok {
			continue
		}
		shuffleLibrary(gs, seat)
		gs.LogEvent(Event{
			Kind:   "shuffle",
			Seat:   seat,
			Target: seat,
			Source: sourceName(src),
		})
	}
}

func shuffleLibrary(gs *GameState, seat int) {
	if seat < 0 || seat >= len(gs.Seats) || gs.Rng == nil {
		return
	}
	lib := gs.Seats[seat].Library
	gs.Rng.Shuffle(len(lib), func(i, j int) {
		lib[i], lib[j] = lib[j], lib[i]
	})
}

// cardMatchesFilter is the card-side filter matcher used by Reanimate,
// Recurse, and other graveyard/exile zone searches. Handles base type,
// creature subtypes, Extra adjectives, color filters, and CMC constraints.
func cardMatchesFilter(c *Card, f gameast.Filter) bool {
	if c == nil {
		return false
	}
	// Use the comprehensive tutor filter matcher — it handles all the
	// same base types, extras, colors, and CMC constraints that apply
	// to any card-side filter (not just tutor searches).
	return cardMatchesTutorFilter(c, f)
}

// cardHasType is defined in cost_modifiers.go — single definition shared
// across the package. Removed duplicate here.

// -----------------------------------------------------------------------------
// Stack / timing
// -----------------------------------------------------------------------------

func resolveCounterSpell(gs *GameState, src *Permanent, e *gameast.CounterSpell) {
	// Generic counterspell resolver — reads the AST's CounterSpell node
	// fields (target filter, unless-pay cost) and resolves them against
	// the game state. Replaces the old Phase 3 MVP "mark top as countered"
	// stub with proper filter-aware targeting.
	//
	// Per-card snowflake handlers (Swan Song, Arcane Denial, Mana Drain,
	// etc.) are dispatched BEFORE this function is called — they handle
	// side effects that can't be expressed in the AST. This function only
	// runs for counterspells that DON'T have a per-card handler.
	casterSeat := controllerSeat(src)

	if e.Unless == nil {
		// "unless its controller discards their hand" (Perplex).
		if resolveCounterUnlessDiscardHand(gs, src, e) {
			return
		}
		if n, ok := counterUnlessXAmount(gs, src, e); ok {
			resolveCounterSpellGenericN(gs, casterSeat, e, n)
			return
		}
	}
	ResolveCounterSpellGeneric(gs, casterSeat, e)
}

func resolveCopySpell(gs *GameState, src *Permanent, e *gameast.CopySpell) {
	controller := controllerSeat(src)
	// §707.2: find the spell to copy on the stack.
	var target *StackItem
	for i := len(gs.Stack) - 1; i >= 0; i-- {
		item := gs.Stack[i]
		if item == nil || item.Countered {
			continue
		}
		if item.Card == nil {
			continue
		}
		// Prefer instant/sorcery if the filter says so; otherwise any spell.
		target = item
		break
	}
	if target == nil {
		gs.LogEvent(Event{
			Kind:    "copy_spell",
			Source:  sourceName(src),
			Details: map[string]interface{}{"copy": "no_target"},
		})
		return
	}
	// §707.2: create a copy of the spell on the stack. The copy is not
	// "cast" — it was "created" directly on the stack (CR §707.10).
	// Route through MintSpellCopy so the inherited SourceInstanceID and
	// EnablerInstanceID are also cleared (the inline DeepCopy+clear here
	// only zeroed InstanceID + EnablerHistory pre-Phase G, leaking the
	// other two lineage fields onto the copy).
	copyCard := MintSpellCopy(gs, target.Card)
	copyItem := &StackItem{
		Controller: controller,
		Card:       copyCard,
		Effect:     target.Effect,
		IsCopy:     true,
		Kind:       target.Kind,
		// CR §707.10b — a copy of a spell with X in its cost copies the
		// CHOSEN X; the controller does NOT pick a new X. Without this the
		// copy resolved with X=0 (Fork / Twincast / Reverberate on a Fireball
		// dealt 0 damage).
		ChosenX: target.ChosenX,
	}
	// CR 707.10: a copy inherits its original targets even when new
	// targets cannot be chosen. Retargeting, where allowed, is separate.
	if len(target.Targets) > 0 {
		copyItem.Targets = append([]Target(nil), target.Targets...)
	}
	PushStackItem(gs, copyItem)
	gs.LogEvent(Event{
		Kind:   "copy_spell",
		Seat:   controller,
		Source: sourceName(src),
		Details: map[string]interface{}{
			"copied":  target.Card.DisplayName(),
			"is_copy": true,
			"rule":    "707.2",
		},
	})
	// CR §207.2c (ability word — no entry of its own) — magecraft fires on COPY of an instant/sorcery just as
	// it does on cast, plus the generic "spell_copied" trigger (The Twelfth
	// Doctor et al.). Both route through the canonical FireSpellCopyTriggers
	// chokepoint, which every other copy-maker (storm, conspire, replicate,
	// casualty, demonstrate, epic, tiered, and the per_card copy-target-spell
	// cards Kalamax/Alania/Riku) now also calls.
	FireSpellCopyTriggers(gs, controller, copyCard, target.Card)
}

func resolveCopyPermanent(gs *GameState, src *Permanent, e *gameast.CopyPermanent) {
	if src == nil {
		gs.LogEvent(Event{Kind: "copy_permanent", Source: sourceName(src)})
		return
	}
	if e.AsToken && noteCopyToken(gs) {
		return // runaway copy loop: the game ended as a draw
	}
	// The copied permanent is the one the effect names
	// (copy_permanent_source.go); only an unrecognised target keeps the
	// old "a creature on the battlefield" pick.
	copySource, known := copyPermanentSource(gs, src, e)
	// "a copy of that card / the exiled card": a card in exile or a
	// graveyard, not a permanent (copy_card_token.go). Checked before the
	// any-creature fallback, which copied a random creature for "the
	// exiled card" (Soul Foundry).
	if copySource == nil && e.AsToken {
		if c := copyCardSource(gs, src, e); c != nil {
			mintTokenCopyOfCard(gs, src, c, src.Controller, false)
			return
		}
	}
	if !known {
		for _, s := range gs.Seats {
			if s == nil {
				continue
			}
			for _, p := range s.Battlefield {
				if p == nil || p == src || !p.IsCreature() {
					continue
				}
				copySource = p
			}
		}
	}
	if copySource == nil {
		gs.LogEvent(Event{
			Kind:    "copy_permanent",
			Source:  sourceName(src),
			Details: map[string]interface{}{"copy": "no_target"},
		})
		return
	}
	if e.AsToken {
		// §707.10f — create a token that's a copy of the target.
		// The token enters as a new permanent; src is NOT modified.
		controller := src.Controller
		// InstanceID gap-walk: route through MintTokenAsCopyOf so the
		// token gets a fresh TK-provenance ID with the source ID
		// recorded as SourceInstanceID. Bare DeepCopy carries the
		// source's ID forward and trips the CardIdentity invariant the
		// instant Loki sees both perms on a battlefield.
		card := MintTokenAsCopyOf(gs, copySource.Card, controller, currentMintEnablerID(gs))
		if card == nil {
			card = copySource.Card.DeepCopy()
			card.Owner = controller
		}
		// MintTokenAsCopyOf already stamps "token"; the bare-DeepCopy
		// fallback path needs it too.
		hasToken := false
		for _, t := range card.Types {
			if t == "token" {
				hasToken = true
				break
			}
		}
		if !hasToken {
			card.Types = append([]string{"token"}, card.Types...)
		}
		// "..., except the token isn't legendary" (Helm of the Host,
		// Miirym; copy_except.go).
		except, _ := ParseCopyExcept(abilityRawForEffect(src.Card, e))
		except.StripLegendary(card)
		p := &Permanent{
			Card:          card,
			Owner:         card.Owner,
			Controller:    controller,
			SummoningSick: true,
			Timestamp:     gs.NextTimestamp(),
			Counters:      map[string]int{},
			Flags:         map[string]int{},
		}
		if len(e.Keywords) > 0 {
			SetKeywordFlags(gs, p, e.Keywords...)
		}
		gs.Seats[controller].Battlefield = append(gs.Seats[controller].Battlefield, p)
		RegisterReplacementsForPermanent(gs, p)
		FirePermanentETBTriggers(gs, p)
		// "Sacrifice it at the beginning of the next end step" names
		// this token (delayed_rider.go).
		chainRecordCreatedTokens(gs, []*Permanent{p})
		gs.LogEvent(Event{
			Kind:   "create_token_copy",
			Seat:   controller,
			Source: sourceName(src),
			Details: map[string]interface{}{
				"copy_of": copySource.Card.DisplayName(),
				"rule":    "707",
			},
		})
		return
	}
	// §707.2 / §613.1a — src becomes a copy of the target.
	CopyPermanentLayered(gs, src, copySource, DurationPermanent)
}

func resolveExtraTurn(gs *GameState, src *Permanent, e *gameast.ExtraTurn) {
	seat := controllerSeat(src)
	GrantExtraTurn(gs, seat)
	gs.LogEvent(Event{
		Kind:   "extra_turn",
		Seat:   seat,
		Source: sourceName(src),
	})
}

func resolveExtraCombat(gs *GameState, src *Permanent, e *gameast.ExtraCombat) {
	gs.Flags["extra_combats_pending"]++
	// Push a vanilla entry onto the queue. AST-resolved ExtraCombat
	// nodes don't carry restrictions or OnBegin hooks. Cards that need
	// those (Bumi Unleashed land-only, Moraug untap-on-begin, etc.)
	// call gs.AddExtraCombat from their per_card handler with the
	// appropriate metadata instead.
	gs.AddExtraCombat(PendingExtraCombat{
		SourceCard: sourceName(src),
	})
	gs.LogEvent(Event{
		Kind:   "extra_combat",
		Seat:   controllerSeat(src),
		Source: sourceName(src),
	})
}

// -----------------------------------------------------------------------------
// Info / reveals (log-only MVP)
// -----------------------------------------------------------------------------

// resolveScry / resolveSurveil carry out the parsed keyword action (CR
// 701.22a, 701.25a) through Scry / Surveil (scry.go), which ask the
// player's hat and reorder the library. They used to only log the event,
// so every scry and surveil resolved from a card's text did nothing.
// Scry 0 is no scry event (CR 701.22b); Scry and Surveil do nothing for 0.
func resolveScry(gs *GameState, src *Permanent, e *gameast.Scry) {
	count, _ := evalNumber(gs, src, &e.Count)
	scryFrom(gs, controllerSeat(src), count, sourceName(src))
}

func resolveSurveil(gs *GameState, src *Permanent, e *gameast.Surveil) {
	count, _ := evalNumber(gs, src, &e.Count)
	surveilFrom(gs, controllerSeat(src), count, sourceName(src))
}

func resolveLookAt(gs *GameState, src *Permanent, e *gameast.LookAt) {
	count, _ := evalNumber(gs, src, &e.Count)
	// "Look at the top four cards of your library": the next sentence
	// picks from them (tutor_from_revealed.go).
	if e.Zone == "library_top_n" && count > 0 {
		gs.lastRevealTop = count
	}
	gs.LogEvent(Event{
		Kind:   "look_at",
		Seat:   controllerSeat(src),
		Source: sourceName(src),
		Amount: count,
	})
}

func resolveReveal(gs *GameState, src *Permanent, e *gameast.Reveal) {
	count, _ := evalNumber(gs, src, &e.Count)
	if e.Source == "top_of_library" && count > 0 {
		gs.lastRevealTop = count // pile_split.go
	}
	gs.LogEvent(Event{
		Kind:   "reveal",
		Seat:   controllerSeat(src),
		Source: sourceName(src),
		Amount: count,
		Details: map[string]interface{}{
			"source": e.Source,
		},
	})
}

// -----------------------------------------------------------------------------
// Win / lose
// -----------------------------------------------------------------------------

func resolveWinGame(gs *GameState, src *Permanent, e *gameast.WinGame) {
	targets := PickTarget(gs, src, e.Target)
	if len(targets) == 0 && src != nil {
		targets = []Target{{Kind: TargetKindSeat, Seat: src.Controller}}
	}
	for _, t := range targets {
		seat, ok := seatFromTarget(t)
		if !ok {
			continue
		}
		gs.Seats[seat].Won = true
		gs.LogEvent(Event{
			Kind:   "win_game",
			Seat:   seat,
			Target: seat,
			Source: sourceName(src),
		})
	}
}

// resolveLoseGame handles the gameast.LoseGame effect node: an effect
// that says "[target player] loses the game" (Phage the Untouchable's
// ETB clause, Door to Nothingness, Lich's Mirror trigger, etc.).
//
// Two invariants this routes through:
//
//  1. CR §614 — fire would_lose_game first so Platinum Angel and
//     similar replacement effects get a chance to cancel before
//     Lost flips. Matches the sba.go life-loss path.
//  2. TurnStructure invariant (invariants.go:918) — a seat with
//     Lost=true AND Life>0 must carry a LossReason. The previous
//     impl skipped this, which surfaced in the R36 goldilocks audit
//     for Phage ("active seat 0 is Lost but life is 20 with no
//     LossReason"). Now stamps LossReason BEFORE Lost so any
//     invariant running mid-resolution sees a consistent state.
//
// LossReason format: "card_effect: <source-name>" if a source is
// available, "card_effect" otherwise. For Phage this gives the
// canonical "card_effect: Phage the Untouchable" tag the audit
// suggested.
func resolveLoseGame(gs *GameState, src *Permanent, e *gameast.LoseGame) {
	if gs == nil {
		return
	}
	targets := PickTarget(gs, src, e.Target)
	srcName := sourceName(src)
	for _, t := range targets {
		seat, ok := seatFromTarget(t)
		if !ok {
			continue
		}
		if seat < 0 || seat >= len(gs.Seats) {
			continue
		}
		s := gs.Seats[seat]
		if s == nil {
			continue
		}
		MarkSeatLostByEffect(gs, seat, srcName)
	}
}

// MarkSeatLostByEffect is the canonical "this seat loses the game from a
// card effect" chokepoint per CR §104.3e. Consults the §614
// would_lose_game replacement chain FIRST (so Platinum Angel / Angel's
// Grace can cancel), then stamps LossReason + LostByEffect + Lost in
// that order so invariants observing the partial transition see a
// consistent state. Emits the standard `lose_game` (or
// `lose_game_replaced`) audit event.
//
// Refactored out of resolveLoseGame so the 9 per_card sites that were
// previously writing `seat.Lost = true` directly (Angel of Destiny,
// Atemsis All-Seeing, Demonic Pact, Etrata the Silencer, Frodo Sauron's
// Bane, Pact cycle, Pact of Negation, Sanguine Exquisite, and the
// emit_helpers opponent-lockstep path) can route through one shared
// implementation. Pre-refactor those sites bypassed §614 entirely,
// breaking Platinum Angel + Angel's Grace cancellation for their losses.
//
// srcSourceName is the human-readable label for the card causing the
// loss (e.g. "Demonic Pact", "Etrata, the Silencer"). Empty string is
// permitted — falls back to "card_effect" without a colon-suffix.
//
// Returns true if the loss was applied (Lost flipped), false if §614
// cancelled it. Callers that need to short-circuit further follow-up
// effects (Demonic Pact's "lose the game" mode, etc.) can read the
// return.
func MarkSeatLostByEffect(gs *GameState, seat int, srcSourceName string) bool {
	if gs == nil || seat < 0 || seat >= len(gs.Seats) {
		return false
	}
	s := gs.Seats[seat]
	if s == nil {
		return false
	}
	if s.Lost {
		// Already lost via some other path — don't double-stamp; don't
		// re-fire the replacement chain (already consumed).
		return false
	}
	reason := "card_effect"
	if srcSourceName != "" {
		reason = "card_effect: " + srcSourceName
	}
	// CR §614: would_lose_game replacement. Platinum Angel + Angel's
	// Grace cancel the loss outright.
	if FireLoseGameEvent(gs, seat) {
		gs.LogEvent(Event{
			Kind:   "lose_game_replaced",
			Seat:   seat,
			Target: seat,
			Source: srcSourceName,
			Details: map[string]interface{}{
				"reason": "would_lose_game_replaced",
				"rule":   "614",
			},
		})
		return false
	}
	// Stamp LossReason BEFORE Lost — invariants.go's TurnStructure
	// check flags Lost+Life>0 with empty LossReason. Ordering matters
	// defensively even though single-goroutine reads collapse the
	// pair. LostByEffect fires alongside so CheckLossConditions can
	// classify cause as LossEffect (CR §104.3e) without LossReason
	// string parsing.
	s.LossReason = reason
	s.LossDetail = &judge.LossReason{Category: judge.LossCategoryEffect, Rule: "104.3e", SourceCard: srcSourceName}
	s.LostByEffect = true
	s.Lost = true
	gs.LogEvent(Event{
		Kind:   "lose_game",
		Seat:   seat,
		Target: seat,
		Source: srcSourceName,
		Details: map[string]interface{}{
			"reason": reason,
			"rule":   "104.3e",
		},
	})
	return true
}

// -----------------------------------------------------------------------------
// Small helpers used across handlers
// -----------------------------------------------------------------------------

func controllerSeat(src *Permanent) int {
	if src == nil {
		return -1
	}
	return src.Controller
}

func sourceName(src *Permanent) string {
	if src == nil || src.Card == nil {
		return ""
	}
	return src.Card.DisplayName()
}

// seatFromTarget extracts a seat index from a Target. For seat targets, returns
// the seat directly. For permanent targets (e.g. "self" base that resolved to
// a permanent instead of a player), returns the permanent's controller.
// Returns -1 if no seat can be determined.
func seatFromTarget(t Target) (int, bool) {
	seat, ok := t.SeatTarget()
	if ok {
		return seat, true
	}
	if t.Kind == TargetKindPermanent && t.Permanent != nil {
		return t.Permanent.Controller, true
	}
	return -1, false
}

// keepGreatestSacrificeCandidates narrows an edict's candidates to those
// tied for the greatest power or mana value ("sacrifices a creature with
// the greatest mana value among creatures they control" — Flare of Malice,
// #1399). by == "" leaves the list alone.
func keepGreatestSacrificeCandidates(gs *GameState, candidates []*Permanent, by string) []*Permanent {
	if by == "" || len(candidates) < 2 {
		return candidates
	}
	value := func(p *Permanent) int {
		if by == "power" {
			return gs.PowerOf(p)
		}
		return p.ManaValue()
	}
	best := value(candidates[0])
	for _, p := range candidates[1:] {
		if v := value(p); v > best {
			best = v
		}
	}
	out := candidates[:0:0]
	for _, p := range candidates {
		if value(p) == best {
			out = append(out, p)
		}
	}
	return out
}

// createTokenPredefinedKind reports the predefined artifact token a
// structured CreateToken names: a single "treasure" / "food" / ... type, or
// a "<x> token or a <y>" choice between two of them, where the controller
// takes the Treasure when it is offered (mana is the more flexible pick),
// else the first. PT, colours and keywords mean it is not one of these.
func createTokenPredefinedKind(e *gameast.CreateToken) (string, bool) {
	if e == nil || e.PT != nil || len(e.Color) > 0 || len(e.Keywords) > 0 {
		return "", false
	}
	// Some exporter rules spell the predefined token's type line out:
	// Deadly Dispute's "create a Treasure token" is types [treasure,
	// artifact, token]. Those words add nothing to a predefined token;
	// left in, the token minted as a blank "treasure artifact token Token"
	// with no mana ability and a different name from every other Treasure
	// (tape r7 g605: Gimbal counted it as a second artifact-token name).
	var types []string
	for _, ty := range e.Types {
		switch strings.ToLower(strings.TrimSpace(ty)) {
		case "artifact", "token":
			continue
		}
		types = append(types, ty)
	}
	if len(types) != 1 {
		return "", false
	}
	t := strings.ToLower(strings.TrimSpace(types[0]))
	if _, ok := residualPredefinedTokens[t]; ok {
		return t, true
	}
	if i := strings.Index(t, " token or "); i > 0 {
		a := t[:i]
		b := strings.TrimSpace(t[i+len(" token or "):])
		b = strings.TrimPrefix(strings.TrimPrefix(b, "an "), "a ")
		b = strings.TrimSuffix(b, " token")
		_, okA := residualPredefinedTokens[a]
		_, okB := residualPredefinedTokens[b]
		if okA && okB {
			if b == "treasure" {
				return b, true
			}
			return a, true
		}
	}
	return "", false
}

// counterFilterExcludesSelfFallback reports whether an empty pick for f
// must stay empty rather than fall back to the source permanent: an "each"
// / "all" filter names every matching permanent, and none means none
// ("put a +1/+1 counter on each other Human you control"). Single-object
// "another target ..." picks keep the old fallback; an empty pick there is
// a no-legal-target question for the stack, not one this answers.
func counterFilterExcludesSelfFallback(f gameast.Filter) bool {
	switch strings.ToLower(strings.TrimSpace(f.Quantifier)) {
	case "each", "all":
		return true
	}
	return false
}

// markResolvingSpellExiled flags the resolving instant/sorcery whose card is
// src's card to be exiled instead of going to the graveyard. It reports
// whether it did.
func markResolvingSpellExiled(gs *GameState, src *Permanent) bool {
	if gs == nil || src == nil || src.Card == nil || len(gs.resolvingItems) == 0 {
		return false
	}
	it := gs.resolvingItems[len(gs.resolvingItems)-1]
	if it == nil || it.Card != src.Card || it.IsCopy || permanentOnBattlefield(gs, src) {
		return false
	}
	if !cardHasType(it.Card, "instant") && !cardHasType(it.Card, "sorcery") {
		return false
	}
	if it.CostMeta == nil {
		it.CostMeta = map[string]interface{}{}
	}
	it.CostMeta["exile_on_resolve"] = true
	return true
}

// markResolvingSpellShuffled flags the resolving instant/sorcery (src is
// its resolution stand-in) to be shuffled into its owner's library when it
// finishes resolving. False when src is not that spell.
func markResolvingSpellShuffled(gs *GameState, src *Permanent) bool {
	if gs == nil || src == nil || src.Card == nil || len(gs.resolvingItems) == 0 {
		return false
	}
	it := gs.resolvingItems[len(gs.resolvingItems)-1]
	if it == nil || it.Card != src.Card || it.IsCopy || permanentOnBattlefield(gs, src) {
		return false
	}
	if !cardHasType(it.Card, "instant") && !cardHasType(it.Card, "sorcery") {
		return false
	}
	if it.CostMeta == nil {
		it.CostMeta = map[string]interface{}{}
	}
	it.CostMeta["shuffle_into_library_on_resolve"] = true
	it.CostMeta["shuffle_self_text"] = true
	return true
}

// chooseCardsFrom keeps the chosen cards that are in cands (no repeats),
// up to n, in the chooser's order.
func chooseCardsFrom(chosen, cands []*Card, n int) []*Card {
	in := make(map[*Card]bool, len(cands))
	for _, c := range cands {
		in[c] = true
	}
	var out []*Card
	for _, c := range chosen {
		if len(out) >= n {
			break
		}
		if in[c] {
			out = append(out, c)
			delete(in, c)
		}
	}
	return out
}

// sourceForbidsRegeneration: the resolving card's text says the creatures
// it destroys can't be regenerated — "It can't be regenerated." (Terminate,
// Dismember's kin) or "They can't be regenerated." (Wrath of God), exported
// as a no_regen_tail / no_regen_tail_it static sentence after the destroy.
// A regeneration shield then does nothing.
func sourceForbidsRegeneration(src *Permanent) bool {
	if src == nil || src.Card == nil || src.Card.AST == nil {
		return false
	}
	for _, ab := range src.Card.AST.Abilities {
		if st, ok := ab.(*gameast.Static); ok && st.Modification != nil {
			switch st.Modification.ModKind {
			case "no_regen_tail", "no_regen_tail_it":
				return true
			}
		}
	}
	return false
}

// isAnnouncedTarget: p is one of the resolving item's announced targets.
func isAnnouncedTarget(gs *GameState, p *Permanent) bool {
	if gs == nil || p == nil {
		return false
	}
	for _, t := range gs.announcedTargets {
		if t.Kind == TargetKindPermanent && t.Permanent == p {
			return true
		}
	}
	return false
}
