package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// r178 — conditional statics were unconditional. Calibration: against
// the pre-r178 tree TestR178_StaticConditionGatesTheEffect fails on its
// FIRST assertion — the +4/+4 is already live with an empty graveyard.

func r178StaticCard(cond *gameast.Condition) *gameast.CardAST {
	return &gameast.CardAST{
		Name: "R178 Gated Buff",
		Abilities: []gameast.Ability{
			&gameast.Static{
				Condition: cond,
				Modification: &gameast.Modification{
					ModKind: "self_buff", Args: []interface{}{4, 4}, Layer: "",
				},
			},
		},
	}
}

// TestR178_StaticConditionGatesTheEffect — the headline. A threshold
// gate must hold the buff off until threshold is live, and the gate must
// be re-read as the graveyard fills, not snapshotted at registration.
func TestR178_StaticConditionGatesTheEffect(t *testing.T) {
	gs := newFixtureGame(t)
	ast := r178StaticCard(&gameast.Condition{Kind: "threshold"})
	p := addBattlefieldWithAST(gs, 0, "R178 Gated Buff", 0, 0, ast, "creature")
	RegisterContinuousEffectsForPermanent(gs, p)

	if c := GetEffectiveCharacteristics(gs, p); c.Power != 0 || c.Toughness != 0 {
		t.Errorf("gated static applied with threshold INACTIVE: %d/%d, want 0/0", c.Power, c.Toughness)
	}

	for i := 0; i < 7; i++ {
		gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, &Card{Name: "Bolt", Types: []string{"instant"}})
	}
	gs.InvalidateCharacteristicsCache()
	if c := GetEffectiveCharacteristics(gs, p); c.Power != 4 || c.Toughness != 4 {
		t.Errorf("gated static did not apply with threshold ACTIVE: %d/%d, want 4/4", c.Power, c.Toughness)
	}

	// And it must switch back off — the gate is live, not one-way.
	gs.Seats[0].Graveyard = gs.Seats[0].Graveyard[:2]
	gs.InvalidateCharacteristicsCache()
	if c := GetEffectiveCharacteristics(gs, p); c.Power != 0 {
		t.Errorf("gated static stayed on after threshold lapsed: %d/%d, want 0/0", c.Power, c.Toughness)
	}
}

// TestR178_GateDoesNotLeakToTheNextPermanent — the gate is scoped to
// ONE Static. The registration loop sets a pending gate that every
// effect it produces inherits, so a stale value would switch off
// abilities that have no condition at all. (The intra-card version of
// this cannot be tested through self_buff: registerAnthemPT keys its
// HandlerID on "ast-self-buff" + the permanent, so a card with two
// self_buff statics collapses them into one regardless of r178 — a
// separate, pre-existing collision.)
func TestR178_GateDoesNotLeakToTheNextPermanent(t *testing.T) {
	gs := newFixtureGame(t)

	gated := addBattlefieldWithAST(gs, 0, "R178 Gated Buff", 0, 0,
		r178StaticCard(&gameast.Condition{Kind: "threshold"}), "creature")
	RegisterContinuousEffectsForPermanent(gs, gated)

	plainAST := &gameast.CardAST{
		Name: "R178 Plain Buff",
		Abilities: []gameast.Ability{
			&gameast.Static{Modification: &gameast.Modification{
				ModKind: "self_buff", Args: []interface{}{1, 1}, Layer: "",
			}},
		},
	}
	plain := addBattlefieldWithAST(gs, 0, "R178 Plain Buff", 0, 0, plainAST, "creature")
	RegisterContinuousEffectsForPermanent(gs, plain)

	// Threshold is inactive. The gated creature stays 0/0; the plain one
	// must be 1/1 — it has no condition to fail.
	if c := GetEffectiveCharacteristics(gs, gated); c.Power != 0 {
		t.Errorf("gated creature: %d/%d, want 0/0", c.Power, c.Toughness)
	}
	if c := GetEffectiveCharacteristics(gs, plain); c.Power != 1 || c.Toughness != 1 {
		t.Errorf("the previous card's gate leaked onto an UNCONDITIONAL static: %d/%d, want 1/1",
			c.Power, c.Toughness)
	}
}

// TestR178_UnreadableStaticConditionStaysOn — deliberately conservative.
// Flipping a gate nobody can read from always-on to always-off would
// silence ~700 nodes (525 "conditional" raw-text + 153 "for_each") on
// the strength of a condition that was never evaluated. Those keep the
// historical behaviour and get counted ONCE per kind.
func TestR178_UnreadableStaticConditionStaysOn(t *testing.T) {
	ResetConditionUnrecognizedForTest()
	ResetUngatedStaticCensusForTest()
	t.Cleanup(ResetConditionUnrecognizedForTest)
	t.Cleanup(ResetUngatedStaticCensusForTest)

	gs := newFixtureGame(t)
	ast := r178StaticCard(&gameast.Condition{
		Kind: "conditional", Args: []interface{}{"as long as something nobody parsed"},
	})
	p := addBattlefieldWithAST(gs, 0, "R178 Gated Buff", 0, 0, ast, "creature")
	RegisterContinuousEffectsForPermanent(gs, p)

	if c := GetEffectiveCharacteristics(gs, p); c.Power != 4 {
		t.Errorf("an unreadable gate switched the static OFF: %d/%d — that trades a known "+
			"fail-open for an unmeasured fail-closed", c.Power, c.Toughness)
	}

	// Recomputing many times must not inflate the census: the count has
	// to measure card coverage, not how often layers were recomputed.
	for i := 0; i < 50; i++ {
		gs.InvalidateCharacteristicsCache()
		GetEffectiveCharacteristics(gs, p)
	}
	got := ConditionUnrecognizedCounts()["static_ungated:conditional"]
	if got != 1 {
		t.Errorf("ungated-static census = %d after 51 layer passes, want exactly 1", got)
	}
}

// TestR178_EvaluableSetMatchesEvalCondition — evaluableConditionKinds is
// a hand-maintained mirror of evalCondition's switch, which is exactly
// the sort of list that rots. If a kind is listed here but evalCondition
// has no arm for it, the gate silently switches a static off whenever
// the fail-closed default fires. Drive every listed kind and fail on any
// that lands on the census.
func TestR178_EvaluableSetMatchesEvalCondition(t *testing.T) {
	ResetConditionUnrecognizedForTest()
	t.Cleanup(ResetConditionUnrecognizedForTest)
	gs, src, _ := r178AW(t)

	for kind := range evaluableConditionKinds {
		evalCondition(gs, src, &gameast.Condition{Kind: kind})
	}
	if got := ConditionUnrecognizedCounts(); len(got) != 0 {
		t.Errorf("evaluableConditionKinds lists kinds evalCondition cannot answer — "+
			"each would silently switch its static OFF: %v", got)
	}
}

// TestR178_AsLongAsStaticGate — Thor files "as long as X, EFFECT" whole
// into Condition{kind:"conditional"}. 374 of the 525 such nodes carry
// that shape. The EFFECT half needs nothing: the Static already
// registered it, and registering it was never the bug. Extracting the
// CONDITION half and gating on it is the whole fix for this family.
func TestR178_AsLongAsStaticGate(t *testing.T) {
	gs := newFixtureGame(t)
	ast := r178StaticCard(&gameast.Condition{
		Kind: "conditional",
		Args: []interface{}{"as long as you control an artifact, this creature gets +4/+4"},
	})
	p := addBattlefieldWithAST(gs, 0, "R178 Gated Buff", 0, 0, ast, "creature")
	RegisterContinuousEffectsForPermanent(gs, p)

	if c := GetEffectiveCharacteristics(gs, p); c.Power != 0 {
		t.Errorf("as-long-as gate applied with no artifact: %d/%d, want 0/0", c.Power, c.Toughness)
	}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, &Permanent{
		Card: &Card{Name: "Sol Ring", Types: []string{"artifact"}}, Controller: 0, Owner: 0,
	})
	gs.InvalidateCharacteristicsCache()
	if c := GetEffectiveCharacteristics(gs, p); c.Power != 4 || c.Toughness != 4 {
		t.Errorf("as-long-as gate stayed shut with an artifact out: %d/%d, want 4/4",
			c.Power, c.Toughness)
	}
}

// TestR178_CompoundGateIsNeverFailOpen — most of parseConditionText's
// whole-clause regexes are anchored at the START only, so they match a
// PREFIX and discard the rest. "as long as it's your turn and you
// control four or more mountains" parsed as plain your_turn: the
// mountain requirement vanished and the gate read satisfied on any turn
// of yours. A conjunction must be refused, not half-answered.
func TestR178_CompoundGateIsNeverFailOpen(t *testing.T) {
	for _, txt := range []string{
		"it's your turn and you control four or more mountains",
		"you control an artifact and an enchantment",
		"you control a desert or there is a desert card in your graveyard",
		"you have descended this turn and an opponent lost life this turn",
		// Not conjunctions, but the same hazard reached another way:
		// the "as long as X, Y" split takes the FIRST comma, so a
		// condition that itself continues past one would be truncated.
		// Both of these must be refused by the filter instead.
		"you control exactly two permanents named ~",
		"this equipment is attached to a creature",
	} {
		if c := reparseRawCondition(&gameast.Condition{
			Kind: "if", Args: []interface{}{txt},
		}); c != nil {
			t.Errorf("compound gate %q accepted as %s%v — only one half would be evaluated",
				txt, c.Kind, c.Args)
		}
	}
	// The numeric comparators legitimately contain "or" and must survive.
	for _, txt := range []string{
		"you have 5 or less life",
		"there are seven or more cards in your graveyard",
		"you control three or more artifacts",
	} {
		if c := reparseRawCondition(&gameast.Condition{
			Kind: "if", Args: []interface{}{txt},
		}); c == nil {
			t.Errorf("the conjunction guard ate a numeric comparator: %q", txt)
		}
	}
}
