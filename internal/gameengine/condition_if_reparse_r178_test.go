package gameengine

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// r178 — "if"/"etb_if" gates carry undecomposed oracle text and fell
// through evalCondition's fail-closed default. Every case below is taken
// verbatim from a Condition{kind:"if"} arg in the 2026-10-16 AST dataset.
//
// Calibration: run this file against the pre-r178 tree and every
// assertion in TestR178_IfGateIsEvaluated, TestR178_ControlNoNegates,
// TestR178_QuantifiedControlCounts, TestR178_SelfTappedIsNotAType and
// TestR178_CovenTextRoutesToCovenActive fails with "want true, got
// false" — the gate answered no on every board.

func r178State(t *testing.T) (*GameState, *Permanent) {
	t.Helper()
	gs := NewGameState(2, rand.New(rand.NewSource(178)), nil)
	src := &Permanent{
		Card:       &Card{Name: "R178 Probe", BasePower: 1, BaseToughness: 1, Types: []string{"creature"}},
		Controller: 0, Owner: 0,
	}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, src)
	return gs, src
}

func r178Put(gs *GameState, seat int, name string, types []string, power int) *Permanent {
	p := &Permanent{
		Card:       &Card{Name: name, Types: types, BasePower: power, BaseToughness: power},
		Controller: seat, Owner: seat,
	}
	gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
	return p
}

func r178Eval(gs *GameState, src *Permanent, text string) bool {
	return evalCondition(gs, src, &gameast.Condition{
		Kind: "if", Args: []interface{}{text},
	})
}

// TestR178_IfGateIsEvaluated — the headline: a raw-text gate now reads
// the board in both directions instead of answering no.
func TestR178_IfGateIsEvaluated(t *testing.T) {
	gs, src := r178State(t)

	if r178Eval(gs, src, "you control an artifact") {
		t.Fatal("\"you control an artifact\" true with no artifact on the battlefield")
	}
	r178Put(gs, 0, "Sol Ring", []string{"artifact"}, 0)
	if !r178Eval(gs, src, "you control an artifact") {
		t.Error("\"you control an artifact\" still false with Sol Ring on the battlefield")
	}

	// A gate that is about the source, not the board.
	if r178Eval(gs, src, "you cast it") {
		t.Error("\"you cast it\" true for a permanent that never went through the cast pipeline")
	}
	src.Flags = map[string]int{"was_cast": 1}
	if !r178Eval(gs, src, "you cast it") {
		t.Error("\"you cast it\" false for a permanent flagged was_cast")
	}
}

// TestR178_UnparseableGateStillFailsClosed — the load-bearing half of
// the change. parseConditionText never returns nil; text it cannot
// decompose comes back as Kind "raw", which evalCondition treats as
// TRUE. Accepting that would have flipped 566 of the corpus's 921 "if"
// nodes (550 cards) from fail-closed to fail-OPEN in one commit.
func TestR178_UnparseableGateStillFailsClosed(t *testing.T) {
	ResetConditionUnrecognizedForTest()
	t.Cleanup(ResetConditionUnrecognizedForTest)
	gs, src := r178State(t)

	// Real corpus clauses with no structured mapping.
	unreadable := []string{
		"an opponent lost life this turn",
		"you've cast a noncreature spell this turn",
		"you have the city's blessing",
		"tribute wasn't paid",
		"one or more of them entered from a graveyard or was cast from a graveyard",
		"you control a creature with the greatest power among creatures on the battlefield",
	}
	for _, text := range unreadable {
		if r178Eval(gs, src, text) {
			t.Errorf("unreadable gate %q returned TRUE — a gate nobody evaluated must not grant", text)
		}
	}
	got := ConditionUnrecognizedCounts()
	if got["if"] != uint64(len(unreadable)) {
		t.Errorf("census under the ORIGINAL kind = %d, want %d (burn-down must stay comparable): %v",
			got["if"], len(unreadable), got)
	}
	if len(got) != 1 {
		t.Errorf("re-parsing leaked extra census kinds: %v", got)
	}
}

// TestR178_NegatedGateIsNeverFailOpen — the specific fail-open this
// change had to dodge. countControlledByType cannot read "untapped", so
// the filter matches nothing; for a NEGATED gate a zero count reads
// "you control none", which would be a confident true while the player
// controls four of them. These must be rejected, not answered.
func TestR178_NegatedGateIsNeverFailOpen(t *testing.T) {
	for _, text := range []string{
		"you control no untapped lands",
		"you control no tapped lands",
		"you control no face-down permanents",
		"you control two or more tapped creatures",
	} {
		c := &gameast.Condition{Kind: "if", Args: []interface{}{text}}
		if inner := reparseRawCondition(c); inner != nil {
			t.Errorf("%q was accepted as %s%v — countControlledByType cannot read its modifier, "+
				"so the answer would be fabricated", text, inner.Kind, inner.Args)
		}
	}
}

// TestR178_ControlNoNegates — before r178 reControlNo was dead code:
// reYouControl's trailing (.+) matched "you control no creatures" first
// and handed "no creatures" to countControlledByType, so the gate read
// false whether or not the player controlled a creature.
func TestR178_ControlNoNegates(t *testing.T) {
	gs, src := r178State(t)
	// src itself is a creature, so seat 0 controls one.
	if r178Eval(gs, src, "you control no creatures") {
		t.Error("\"you control no creatures\" true while controlling a creature")
	}
	gs.Seats[0].Battlefield = nil
	if !r178Eval(gs, src, "you control no creatures") {
		t.Error("\"you control no creatures\" false with an empty battlefield")
	}
}

// TestR178_QuantifiedControlCounts — the quantifier used to stay glued
// to the filter ("three or more artifacts"), which matched no permanent,
// so every quantified control gate read zero. Also covers the plural:
// oracle text says "artifacts", Card.Types says "artifact".
func TestR178_QuantifiedControlCounts(t *testing.T) {
	gs, src := r178State(t)
	for i := 0; i < 2; i++ {
		r178Put(gs, 0, "Mox", []string{"artifact"}, 0)
	}
	if r178Eval(gs, src, "you control three or more artifacts") {
		t.Error("three-or-more satisfied by two artifacts")
	}
	r178Put(gs, 0, "Mox", []string{"artifact"}, 0)
	if !r178Eval(gs, src, "you control three or more artifacts") {
		t.Error("three-or-more false with three artifacts on the battlefield")
	}
	// The "or fewer" direction, and the irregular plural.
	if !r178Eval(gs, src, "you control three or fewer lands") {
		t.Error("three-or-fewer-lands false with zero lands")
	}
	for i := 0; i < 4; i++ {
		r178Put(gs, 0, "Forest", []string{"land"}, 0)
	}
	if r178Eval(gs, src, "you control three or fewer lands") {
		t.Error("three-or-fewer-lands true with four lands")
	}
}

// TestR178_SelfTappedIsNotAType — reSelfIs is greedy enough to claim
// "this creature is tapped" as a TYPE check, and self_is_type answers
// that false forever. 12 nodes in the corpus.
func TestR178_SelfTappedIsNotAType(t *testing.T) {
	gs, src := r178State(t)
	if r178Eval(gs, src, "this creature is tapped") {
		t.Error("untapped source read as tapped")
	}
	if !r178Eval(gs, src, "this creature is untapped") {
		t.Error("untapped source did not satisfy \"is untapped\"")
	}
	src.Tapped = true
	if !r178Eval(gs, src, "this creature is tapped") {
		t.Error("tapped source did not satisfy \"is tapped\"")
	}
	if r178Eval(gs, src, "this creature is untapped") {
		t.Error("tapped source satisfied \"is untapped\"")
	}
	// A state clause the engine does NOT track must stay unrecognized
	// rather than pose as an evaluated type gate.
	for _, text := range []string{
		"this creature is suspected",
		"this creature is monstrous",
		"that creature is 1/1",
	} {
		if c := reparseRawCondition(&gameast.Condition{Kind: "if", Args: []interface{}{text}}); c != nil {
			t.Errorf("%q accepted as %s%v — it is not a card type", text, c.Kind, c.Args)
		}
	}
}

// TestR178_CovenTextRoutesToCovenActive — "you control three or more
// creatures with different powers" is coven spelled out; CovenActive
// already answers it, while countControlledByType cannot.
func TestR178_CovenTextRoutesToCovenActive(t *testing.T) {
	gs, src := r178State(t)
	const coven = "you control three or more creatures with different powers"
	if r178Eval(gs, src, coven) {
		t.Error("coven satisfied by one creature")
	}
	r178Put(gs, 0, "Bear", []string{"creature"}, 2)
	r178Put(gs, 0, "Elk", []string{"creature"}, 3)
	if !r178Eval(gs, src, coven) {
		t.Error("coven false with powers 1/2/3 on the battlefield")
	}
	// Three creatures sharing a power is not coven.
	gs2, src2 := r178State(t)
	r178Put(gs2, 0, "Clone", []string{"creature"}, 1)
	r178Put(gs2, 0, "Clone", []string{"creature"}, 1)
	if r178Eval(gs2, src2, coven) {
		t.Error("coven satisfied by three creatures of the same power")
	}
}

// TestR178_EtbIfTakesTheSamePath — etb_if carries the identical
// raw-text shape (22 corpus nodes) and was failing closed too.
func TestR178_EtbIfTakesTheSamePath(t *testing.T) {
	gs, src := r178State(t)
	src.Flags = map[string]int{"was_cast": 1, "cast_from_hand": 1}
	got := evalCondition(gs, src, &gameast.Condition{
		Kind: "etb_if", Args: []interface{}{"you cast it from your hand"},
	})
	if !got {
		t.Error("etb_if \"you cast it from your hand\" false for a card cast from hand")
	}
}

// TestR178_SingularizeFilter — the plural rule in isolation, including
// the irregulars that would otherwise lose a letter ("plains" -> "plain").
func TestR178_SingularizeFilter(t *testing.T) {
	cases := map[string]string{
		"artifacts":       "artifact",
		"creatures":       "creature",
		"gates":           "gate",
		"treasures":       "treasure",
		"snow permanents": "snow permanent",
		"elves":           "elf",
		"wolves":          "wolf",
		"plains":          "", // its own plural — must not become "plain"
		"artifact":        "", // already singular
		"lotus":           "",
	}
	for in, want := range cases {
		if got := singularizeFilter(in); got != want {
			t.Errorf("singularizeFilter(%q) = %q, want %q", in, got, want)
		}
	}
}
