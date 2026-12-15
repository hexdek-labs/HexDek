package gameengine

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// r178 — ability-word gates in CONDITION position. Each predicate below
// already existed and was already tested in its own right; evalCondition
// just never called any of them, so the gate failed closed.
//
// Calibration: every assertion in TestR178_AbilityWordGates fails
// against the pre-r178 tree with "gate false when the ability word is
// ACTIVE", and the census test fails because the kinds were counted as
// unrecognized instead of answered.

func r178AW(t *testing.T) (*GameState, *Permanent, *Seat) {
	t.Helper()
	gs := NewGameState(2, rand.New(rand.NewSource(778)), nil)
	src := &Permanent{
		Card:       &Card{Name: "R178 Word", Types: []string{"creature"}, BasePower: 1, BaseToughness: 1},
		Controller: 0, Owner: 0,
	}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, src)
	return gs, src, gs.Seats[0]
}

func r178Gate(gs *GameState, src *Permanent, kind string) bool {
	return evalCondition(gs, src, &gameast.Condition{Kind: kind})
}

func TestR178_AbilityWordGates(t *testing.T) {
	// threshold — seven or more cards in the graveyard.
	gs, src, seat := r178AW(t)
	if r178Gate(gs, src, "threshold") {
		t.Error("threshold true with an empty graveyard")
	}
	for i := 0; i < 7; i++ {
		seat.Graveyard = append(seat.Graveyard, &Card{Name: "Bolt", Types: []string{"instant"}})
	}
	if !r178Gate(gs, src, "threshold") {
		t.Error("threshold false with seven cards in the graveyard")
	}

	// metalcraft — three or more artifacts.
	gs2, src2, seat2 := r178AW(t)
	if r178Gate(gs2, src2, "metalcraft") {
		t.Error("metalcraft true with no artifacts")
	}
	for i := 0; i < 3; i++ {
		seat2.Battlefield = append(seat2.Battlefield, &Permanent{
			Card: &Card{Name: "Mox", Types: []string{"artifact"}}, Controller: 0, Owner: 0,
		})
	}
	if !r178Gate(gs2, src2, "metalcraft") {
		t.Error("metalcraft false with three artifacts")
	}

	// ferocious — a creature with power 4 or greater.
	gs3, src3, seat3 := r178AW(t)
	if r178Gate(gs3, src3, "ferocious") {
		t.Error("ferocious true with only a 1/1")
	}
	seat3.Battlefield = append(seat3.Battlefield, &Permanent{
		Card:       &Card{Name: "Beast", Types: []string{"creature"}, BasePower: 4, BaseToughness: 4},
		Controller: 0, Owner: 0,
	})
	if !r178Gate(gs3, src3, "ferocious") {
		t.Error("ferocious false with a 4/4 on the battlefield")
	}

	// raid — attacked this turn.
	gs4, src4, seat4 := r178AW(t)
	if r178Gate(gs4, src4, "raid") {
		t.Error("raid true before attacking")
	}
	seat4.Turn.Attacked = true
	if !r178Gate(gs4, src4, "raid") {
		t.Error("raid false after attacking")
	}

	// gained_life_this_turn.
	gs5, src5, seat5 := r178AW(t)
	if r178Gate(gs5, src5, "gained_life_this_turn") {
		t.Error("gained_life true before gaining any")
	}
	GainLife(gs5, 0, 3, "test")
	if !r178Gate(gs5, src5, "gained_life_this_turn") {
		t.Error("gained_life false after gaining 3")
	}
	_ = seat5

	// no_creatures_on_battlefield is board-wide, not per-seat.
	gs6, src6, _ := r178AW(t)
	if r178Gate(gs6, src6, "no_creatures_on_battlefield") {
		t.Error("no-creatures true while the source itself is a creature")
	}
	gs6.Seats[0].Battlefield = nil
	if !r178Gate(gs6, src6, "no_creatures_on_battlefield") {
		t.Error("no-creatures false with every battlefield empty")
	}
	gs6.Seats[1].Battlefield = append(gs6.Seats[1].Battlefield, &Permanent{
		Card: &Card{Name: "Bear", Types: []string{"creature"}}, Controller: 1, Owner: 1,
	})
	if r178Gate(gs6, src6, "no_creatures_on_battlefield") {
		t.Error("no-creatures true while an OPPONENT controls a creature — the gate is board-wide")
	}
}

// TestR178_AbilityWordAliases — Thor emits two spellings for two of
// these; the unaliased one used to fail closed next to a working twin.
func TestR178_AbilityWordAliases(t *testing.T) {
	gs, src, _ := r178AW(t)
	src.Flags = map[string]int{"kicked": 1}
	if !evalCondition(gs, src, &gameast.Condition{Kind: "was_kicked"}) {
		t.Error("was_kicked false for a kicked permanent (kicked works)")
	}
	gs.Flags["descended_0"] = 1
	if !evalCondition(gs, src, &gameast.Condition{Kind: "you_descended_this_turn"}) {
		t.Error("you_descended_this_turn false after descending (descended_this_turn works)")
	}
}

// TestR178_UnanswerableWordsStayCounted — the gates whose AST does not
// carry enough to answer them must keep failing closed AND keep being
// counted, rather than being retired with a guess.
func TestR178_UnanswerableWordsStayCounted(t *testing.T) {
	ResetConditionUnrecognizedForTest()
	t.Cleanup(ResetConditionUnrecognizedForTest)
	gs, src, _ := r178AW(t)

	// domain is a COUNT with no threshold in args; did_prior_action
	// names no action; the twins need previous-turn spell history the
	// engine does not keep; landfall has no per-seat flag.
	for _, kind := range []string{
		"domain", "did_prior_action", "no_spells_cast_last_turn",
		"two_plus_spells_cast_last_turn", "landfall",
	} {
		if evalCondition(gs, src, &gameast.Condition{Kind: kind}) {
			t.Errorf("%q answered TRUE — nothing in the AST supports that", kind)
		}
		if got := ConditionUnrecognizedCounts()[kind]; got != 1 {
			t.Errorf("%q census = %d, want 1 — it must stay on the burn-down list", kind, got)
		}
	}

	// And the ones we DID wire must no longer be counted at all.
	ResetConditionUnrecognizedForTest()
	for _, kind := range []string{
		"threshold", "delirium", "metalcraft", "spell_mastery",
		"ferocious", "raid", "gained_life_this_turn",
		"it_was_a_creature", "no_creatures_on_battlefield",
		"was_kicked", "you_descended_this_turn",
	} {
		evalCondition(gs, src, &gameast.Condition{Kind: kind})
	}
	if got := ConditionUnrecognizedCounts(); len(got) != 0 {
		t.Errorf("wired ability words are still counted as unrecognized: %v", got)
	}
}
