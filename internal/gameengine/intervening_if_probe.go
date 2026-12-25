package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// intervening_if_probe.go — check a triggered ability's intervening "if"
// when the trigger event happens, not only when it resolves.
//
// CR 603.4: "When/Whenever/At [trigger event], if [condition], [effect]"
// checks the condition when the trigger event occurs; the ability
// triggers only if it is true, and checks again as it resolves.
//
// The parser almost never fills Triggered.InterveningIf. It renders the
// clause as a top-level Conditional effect instead ("at the beginning of
// your upkeep, if you control three or more artifacts, you gain 1 life"
// → Conditional{if "you control three or more artifacts", GainLife}).
// The resolution half already works (resolveConditional evaluates it), but
// the trigger-time half was missing, so Inventors' Fair, Emeria, Ragost,
// Queen Marchesa and every werewolf's "if no spells were cast last turn,
// transform" put an ability on the stack every step and resolved it doing
// nothing (tape r4, #1465).

// headInterveningIf returns the condition of trig's intervening "if"
// clause: the explicit InterveningIf when the parser filled it, otherwise
// a top-level Conditional effect (no else branch) whose text puts the "if"
// immediately after the trigger condition. A trailing "..., do X if Y" is
// an ordinary conditional (CR 603.4 applies only to an "if" that
// immediately follows the trigger condition) and returns nil.
func headInterveningIf(trig *gameast.Triggered) *gameast.Condition {
	if trig == nil {
		return nil
	}
	if trig.InterveningIf != nil {
		return trig.InterveningIf
	}
	eff := trig.Effect
	// "..., if X, do A. If you do, do B." parses to a Sequence whose
	// first item is the head conditional; the clause still gates the
	// whole ability.
	if seq, ok := eff.(*gameast.Sequence); ok && len(seq.Items) > 0 {
		eff = seq.Items[0]
	}
	var head *gameast.Condition
	if cond, ok := eff.(*gameast.Conditional); ok && cond.Condition != nil && cond.ElseBody == nil && cond.Body != nil {
		head = cond.Condition
	} else if me, ok := eff.(*gameast.ModificationEffect); ok && me.ModKind == "conditional_effect" {
		// "at the beginning of your end step, if you control four or more
		// creatures, transform ~" can export as a conditional_effect
		// carrying the whole "if X, Y" text (tape r6: Growing Rites of
		// Itlimoc triggered every end step with the condition false).
		head = conditionalEffectHeadCondition(modArgString(me.Args, 0))
	}
	if head == nil {
		return nil
	}
	raw := strings.ToLower(trig.Raw)
	// Drop an ability-word / flavor-word prefix ("Raid — at the ...").
	if i := strings.Index(raw, " — "); i >= 0 && i < 40 {
		raw = raw[i+len(" — "):]
	}
	raw = strings.TrimSpace(raw)
	if !strings.HasPrefix(raw, "at the beginning of ") && !strings.HasPrefix(raw, "whenever ") &&
		!strings.HasPrefix(raw, "when ") {
		return nil
	}
	comma := strings.Index(raw, ",")
	if comma < 0 || !strings.HasPrefix(strings.TrimSpace(raw[comma+1:]), "if ") {
		return nil
	}
	return head
}

// conditionalEffectHeadCondition reads X out of a conditional_effect's
// "if X, Y" text as an "if" condition (the evaluator reparses it).
func conditionalEffectHeadCondition(text string) *gameast.Condition {
	t := strings.ToLower(strings.TrimSpace(text))
	if !strings.HasPrefix(t, "if ") {
		return nil
	}
	comma := strings.Index(t, ",")
	if comma < 0 {
		return nil
	}
	x := strings.TrimSpace(t[len("if "):comma])
	if x == "" {
		return nil
	}
	return &gameast.Condition{Kind: "if", Args: []interface{}{x}}
}

// interveningIfProbeSkipKinds are condition kinds that must not be
// evaluated outside resolution: they pay costs or read the outcome of
// the previous instruction in the resolving ability.
var interveningIfProbeSkipKinds = map[string]bool{
	"paid_optional_cost": true,
	"did_prior_action":   true,
	"raw":                true,
}

// interveningIfFalseAtTrigger reports whether trig's intervening "if" is
// known to be false right now. Conditions the evaluator cannot answer
// report false (keep the trigger) and are left for resolution, which
// still evaluates them and counts them in the unrecognized census.
func interveningIfFalseAtTrigger(gs *GameState, src *Permanent, trig *gameast.Triggered) bool {
	cond := headInterveningIf(trig)
	if gs == nil || src == nil || cond == nil || interveningIfProbeSkipKinds[cond.Kind] {
		return false
	}
	val, known := probeCondition(gs, src, cond)
	return known && !val
}

// probeCondition evaluates c without side effects on the census or the
// event log. known=false means the evaluator hit its fail-closed default
// (an unrecognized condition), so the false it returned is not an answer.
func probeCondition(gs *GameState, src *Permanent, c *gameast.Condition) (val, known bool) {
	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	prevProbe, prevUnknown := gs.Flags[condProbeFlag], gs.Flags[condProbeUnknownFlag]
	gs.Flags[condProbeFlag] = prevProbe + 1
	gs.Flags[condProbeUnknownFlag] = 0
	val = evalCondition(gs, src, c)
	known = gs.Flags[condProbeUnknownFlag] == 0
	gs.Flags[condProbeFlag] = prevProbe
	if prevUnknown == 0 {
		delete(gs.Flags, condProbeUnknownFlag)
	} else {
		gs.Flags[condProbeUnknownFlag] = prevUnknown
	}
	if prevProbe == 0 {
		delete(gs.Flags, condProbeFlag)
	}
	return val, known
}

const (
	condProbeFlag        = "_cond_probe"
	condProbeUnknownFlag = "_cond_probe_unknown"
)

// logInterveningIfSuppressed records a trigger that did not trigger
// because its intervening "if" was false when the event happened.
func logInterveningIfSuppressed(gs *GameState, src *Permanent) {
	gs.LogEvent(Event{
		Kind: "trigger_suppressed", Seat: src.Controller, Target: -1,
		Source: sourceName(src),
		Details: map[string]interface{}{
			"reason": "intervening_if_false_at_trigger",
			"rule":   "603.4",
		},
	})
}

// stateOnlyConditionKind reports whether an evaluable condition kind reads
// only game state (not the triggering event or a spell being cast), so it
// can be answered for any triggered ability at the moment it triggers.
func stateOnlyConditionKind(kind string) bool {
	switch kind {
	case "it_was_a_creature", "kicked", "was_kicked", colorsSpentCondKind:
		return false
	}
	return evaluableConditionKinds[kind]
}

// interveningIfStateFalse is interveningIfFalseAtTrigger restricted to
// state-only conditions, for trigger sites (attack, enter, dies, ...)
// whose event context the evaluator cannot see at trigger time.
func interveningIfStateFalse(gs *GameState, src *Permanent, trig *gameast.Triggered) bool {
	cond := headInterveningIf(trig)
	if gs == nil || src == nil || cond == nil {
		return false
	}
	kind := cond.Kind
	if rawConditionKinds[kind] {
		inner := reparseRawCondition(cond)
		if inner == nil {
			return false
		}
		kind = inner.Kind
	}
	if !stateOnlyConditionKind(kind) {
		return false
	}
	val, known := probeCondition(gs, src, cond)
	return known && !val
}

// triggerFunctionsFromGraveyard reports whether a triggered ability's text
// is one that works only while its card is in the graveyard ("if this card
// is in your graveyard, ...", "return this card from your graveyard to
// ..."). On the battlefield it never triggers (#1465 r5: Nether Spirit's
// upkeep trigger fired while it was on the battlefield).
func triggerFunctionsFromGraveyard(raw string) bool {
	r := strings.ToLower(raw)
	return strings.Contains(r, "this card is in your graveyard") ||
		// Current templating names the card by its type ("if this
		// creature is in your graveyard", tape r7 g604: Genesis) or by
		// the ~ placeholder.
		strings.Contains(r, "if this creature is in your graveyard") ||
		strings.Contains(r, "if ~ is in your graveyard") ||
		strings.Contains(r, "this card is the only creature card in your graveyard") ||
		strings.Contains(r, "this card from your graveyard")
}
