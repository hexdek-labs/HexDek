package gameengine

import (
	"regexp"
	"strings"
	"sync"

	"github.com/hexdek/hexdek/internal/gameast"
)

// r178 — conditional statics were UNCONDITIONAL.
//
// registerASTStaticEffects walks a card's Static abilities and registers
// a continuous effect per Modification. It never read Static.Condition.
// So "as long as you have threshold, creatures you control get +1/+0"
// registered a permanent, always-on anthem: the gate was dropped at
// registration and never consulted again.
//
// Proven, not inferred: a probe card with
// Static{Condition: threshold, Modification: self_buff +4/+4} on a 0/0
// body read 4/4 with an EMPTY graveyard, and still 4/4 with seven cards
// in it. The condition changed nothing in either direction.
//
// 1,121 Static nodes across 1,079 cards carry a condition in the
// 2026-10-16 AST dataset. This is a fail-OPEN bug — the board carries
// buffs, anthems and grants whose stated requirement is not met — which
// is the opposite sign from the "inert statics" I had previously
// reported, and strictly worse: an inert ability is a visible no-op, an
// ungated one silently changes combat math.
//
// ContinuousEffect already had the right mechanism: Predicate, "called
// fresh on every layer pass so post-mutation state is observable." The
// gate has to be live for the same reason coven does (a creature
// entering or a +1/+1 counter flips it mid-turn), so this evaluates in
// applyLayer's candidate filter, next to the §702.26a phased-out skip,
// rather than deciding once at registration.
//
// DELIBERATELY CONSERVATIVE: only a condition kind evalCondition can
// actually answer gates its effect. A kind it cannot answer keeps the
// current always-on behaviour. Flipping those to off would silence the
// 525 "conditional" nodes (raw undecomposed text) and 153 "for_each"
// nodes in one commit on the strength of a gate nobody has read —
// trading a known fail-open for an unmeasured fail-closed across ~700
// nodes. They are counted instead, once each, and that count is the
// burn-down list.

// evaluableConditionKinds is every Condition kind evalCondition answers
// from state rather than falling through to its fail-closed default.
//
// It is a hand-maintained mirror of that switch, which is exactly the
// kind of list that rots. TestR178_EvaluableSetMatchesEvalCondition
// drives every kind in this set through evalCondition and fails if any
// of them lands on the census — so drift shows up as a red test rather
// than as a static quietly ungating itself.
var evaluableConditionKinds = map[string]bool{
	"life_threshold":                true,
	"you_control":                   true,
	"you_dont_control":              true,
	"you_control_count":             true,
	"you_control_creature_power_ge": true,
	"you_control_commander":         true,
	"lieutenant":                    true,
	"card_count_zone":               true,
	"you_attacked_this_turn":        true,
	"combat_damage_by_subtype":      true,
	"kicked":                        true,
	"was_kicked":                    true,
	"hellbent":                      true,
	"coven":                         true,
	"descended_this_turn":           true,
	"you_descended_this_turn":       true,
	"opponent_discarded_this_turn":  true,
	"first_combat_phase":            true,
	"not_your_turn":                 true,
	"your_turn":                     true,
	"counter_on_self":               true,
	"self_has_counter":              true,
	"self_is_type":                  true,
	"self_is_tapped":                true,
	"self_is_untapped":              true,
	"permanent_left_this_turn":      true,
	"self_was_cast":                 true,
	"self_was_not_cast":             true,
	"threshold":                     true,
	"delirium":                      true,
	"metalcraft":                    true,
	"spell_mastery":                 true,
	"ferocious":                     true,
	"raid":                          true,
	"morbid":                        true,
	"creature_died_this_turn":       true,
	"fateful_hour":                  true,
	"you_are_monarch":               true,
	"gained_life_this_turn":         true,
	"it_was_a_creature":             true,
	"no_creatures_on_battlefield":   true,
	compareOpponentCondKind:         true,
	colorsSpentCondKind:             true,
	// Intentionally absent: "mana_spent" and "raw" are recognized by
	// evalCondition but both answer a flat TRUE, so gating on them is
	// indistinguishable from not gating at all — and listing them would
	// claim a gate that is not one.
}

// StaticConditionIsEvaluable reports whether a static's condition can
// gate its effect, as opposed to being left always-on and counted.
func StaticConditionIsEvaluable(c *gameast.Condition) bool {
	if c == nil {
		return false
	}
	// A raw-text gate counts as evaluable when its text decomposes into
	// something answerable — the same test r178 applies in evalCondition.
	if rawConditionKinds[c.Kind] {
		return reparseRawCondition(c) != nil
	}
	return evaluableConditionKinds[c.Kind]
}

// ungatedStaticOnce keeps the census for an un-answerable static
// condition to ONE bump per kind per process. Without it the count
// would be driven by how often layers are recomputed — thirteen
// applyLayer calls per GetEffectiveCharacteristics, thousands of times
// per game — and would measure cache churn, not card coverage.
var ungatedStaticOnce sync.Map

func noteUngatedStaticCondition(kind string) {
	if kind == "" {
		kind = "(empty)"
	}
	if _, loaded := ungatedStaticOnce.LoadOrStore(kind, true); loaded {
		return
	}
	bumpConditionUnrecognized("static_ungated:" + kind)
}

// ResetUngatedStaticCensusForTest clears the once-per-kind latch.
func ResetUngatedStaticCensusForTest() {
	ungatedStaticOnce.Range(func(k, _ interface{}) bool {
		ungatedStaticOnce.Delete(k)
		return true
	})
}

// staticConditionApplies is applyLayer's gate. An effect with no static
// condition always applies; one whose condition cannot be answered keeps
// the historical always-on behaviour and is counted once.
func staticConditionApplies(gs *GameState, ce *ContinuousEffect) bool {
	if ce == nil || ce.StaticCondition == nil {
		return true
	}
	if !StaticConditionIsEvaluable(ce.StaticCondition) {
		noteUngatedStaticCondition(ce.StaticCondition.Kind)
		return true
	}
	return evalCondition(gs, ce.SourcePerm, ce.StaticCondition)
}

// reAsLongAs matches the "as long as <CONDITION>, <EFFECT>" clause that
// Thor files whole into Condition{kind:"conditional", args:[...]}.
//
// 374 of the 525 "conditional" nodes carry this shape (348 cards). The
// EFFECT half needs no work here — it is the Modification that the
// Static already registered, and registering it was never the bug.
// Dropping the CONDITION half was. So extracting just the condition and
// using it as the gate is the entire fix for this family.
var reAsLongAs = regexp.MustCompile(`(?i)^as long as (.+?), (.+)$`)

// staticGateFor turns a Static's raw condition into a structured one the
// layer path can answer, or returns it unchanged when it cannot.
//
// Resolved ONCE, at registration. applyLayer runs its candidate filter
// thirteen times per GetEffectiveCharacteristics and thousands of times
// per game; running a regex and the text parser in there would put card
// text parsing on the hottest path in the engine. The derived condition
// is structured, so the gate evaluates exactly like any other.
func staticGateFor(c *gameast.Condition) *gameast.Condition {
	if c == nil {
		return nil
	}
	if rawConditionKinds[c.Kind] {
		if inner := reparseRawCondition(c); inner != nil {
			return inner
		}
		return c
	}
	if c.Kind == "conditional" && len(c.Args) > 0 {
		if txt, ok := c.Args[0].(string); ok {
			if m := reAsLongAs.FindStringSubmatch(strings.TrimSpace(txt)); m != nil {
				if inner := reparseRawCondition(&gameast.Condition{
					Kind: "if", Args: []interface{}{m[1]},
				}); inner != nil {
					return inner
				}
			}
		}
	}
	return c
}
