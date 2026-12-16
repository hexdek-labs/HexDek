package gameengine

import "testing"

// r179 — regressions for resolveTriageResidual (residual_triage_r179.go).
//
// Each arm is pinned on two axes: it MUTATES state through the canonical
// primitive, and it returns false (leaving the node on the telemetry census)
// whenever it cannot actually execute. Stubbing any single arm's body out
// fails at least one test here.

// triageBottomHat bottoms the first looked card on a scry and bins the first
// looked card on a surveil, so both primitives produce an observable change.
type triageBottomHat struct{ GreedyHatStub }

func (*triageBottomHat) ChooseScry(gs *GameState, seatIdx int, cards []*Card) (top, bottom []*Card) {
	if len(cards) == 0 {
		return nil, nil
	}
	return cards[1:], cards[:1]
}

func (*triageBottomHat) ChooseSurveil(gs *GameState, seatIdx int, cards []*Card) (graveyard, top []*Card) {
	if len(cards) == 0 {
		return nil, nil
	}
	return cards[:1], cards[1:]
}

func newTriageGame(t *testing.T, hat Hat) (*GameState, *Permanent) {
	t.Helper()
	gs := NewGameState(2, nil, nil)
	gs.Seats[0].Hat = hat
	gs.Seats[0].Library = []*Card{
		{Name: "LibA", Types: []string{"instant"}},
		{Name: "LibB", Types: []string{"instant"}},
		{Name: "LibC", Types: []string{"instant"}},
		{Name: "LibD", Types: []string{"instant"}},
	}
	src := addBattlefield(gs, 0, "Triage Source", 2, 2, "creature")
	return gs, src
}

func TestTriageResidual_ScryReordersLibrary(t *testing.T) {
	gs, src := newTriageGame(t, &triageBottomHat{})
	before := gs.Seats[0].Library[0]

	if !resolveTriageResidual(gs, src, "scry 2") {
		t.Fatal("scry 2 should report handled after reordering the library")
	}
	if len(gs.Seats[0].Library) != 4 {
		t.Fatalf("scry must not change library size, got %d", len(gs.Seats[0].Library))
	}
	if gs.Seats[0].Library[0] == before {
		t.Fatal("scry 2 did not reorder the library (top card unchanged)")
	}
	if gs.Seats[0].Library[len(gs.Seats[0].Library)-1] != before {
		t.Fatal("bottomed card should be on the bottom of the library")
	}
}

// Strict-contract pin: when the hat keeps everything on top, scry changes no
// game state, so the arm must NOT claim the node.
func TestTriageResidual_ScryKeepAllOnTopReportsUnhandled(t *testing.T) {
	gs, src := newTriageGame(t, &GreedyHatStub{})
	if resolveTriageResidual(gs, src, "scry 2") {
		t.Fatal("a scry that changed nothing must report unhandled")
	}
}

func TestTriageResidual_ScryEmptyLibraryReportsUnhandled(t *testing.T) {
	gs, src := newTriageGame(t, &triageBottomHat{})
	gs.Seats[0].Library = nil
	if resolveTriageResidual(gs, src, "scry 2") {
		t.Fatal("scry with an empty library must report unhandled")
	}
}

func TestTriageResidual_SurveilBinsToGraveyard(t *testing.T) {
	gs, src := newTriageGame(t, &triageBottomHat{})

	if !resolveTriageResidual(gs, src, "surveil 2") {
		t.Fatal("surveil 2 should report handled")
	}
	if got := len(gs.Seats[0].Graveyard); got != 1 {
		t.Fatalf("expected 1 card surveilled into the graveyard, got %d", got)
	}
	if got := len(gs.Seats[0].Library); got != 3 {
		t.Fatalf("expected library 4 -> 3 after surveil 2, got %d", got)
	}
}

func TestTriageResidual_InvestigateCreatesClue(t *testing.T) {
	gs, src := newTriageGame(t, &GreedyHatStub{})
	before := len(gs.Seats[0].Battlefield)

	if !resolveTriageResidual(gs, src, "investigate") {
		t.Fatal("investigate should report handled")
	}
	if len(gs.Seats[0].Battlefield) != before+1 {
		t.Fatalf("investigate should mint exactly one Clue, battlefield %d -> %d",
			before, len(gs.Seats[0].Battlefield))
	}
	found := false
	for _, p := range gs.Seats[0].Battlefield {
		if p != nil && p.Card != nil && p.Card.Name == "Clue Token" {
			found = true
		}
	}
	if !found {
		t.Fatal("expected a Clue token on the battlefield")
	}
}

func TestTriageResidual_ConniveDrawsAndDiscards(t *testing.T) {
	gs, src := newTriageGame(t, &GreedyHatStub{})
	libBefore := len(gs.Seats[0].Library)

	if !resolveTriageResidual(gs, src, "he connives") {
		t.Fatal("'he connives' should report handled")
	}
	if len(gs.Seats[0].Library) != libBefore-1 {
		t.Fatalf("connive should draw one card, library %d -> %d",
			libBefore, len(gs.Seats[0].Library))
	}
	if len(gs.Seats[0].Graveyard) != 1 {
		t.Fatalf("connive should discard one card, graveyard = %d",
			len(gs.Seats[0].Graveyard))
	}
	if src.Counters["+1/+1"] != 1 {
		t.Fatalf("conniving permanent should get a +1/+1 counter for the nonland discard, got %d",
			src.Counters["+1/+1"])
	}
}

// A severed head with no condition in it is accepted: the trailing clause is
// the whole effect of the node.
func TestTriageResidual_TrailingClauseAccepted(t *testing.T) {
	gs, src := newTriageGame(t, &triageBottomHat{})
	if !resolveTriageResidual(gs, src, "the battlefield, scry 1") {
		t.Fatal("trailing 'scry 1' clause should be executed")
	}
}

// A conditional or unstripped flavor-word head must be refused outright: the
// condition is not evaluated anywhere, so firing the tail would scry in states
// where the printed card would not.
func TestTriageResidual_ConditionalHeadRefused(t *testing.T) {
	for _, raw := range []string{
		"adamant - if at least three blue mana was spent to cast this spell, scry 3",
		"alliance - whenever another creature you control enters, scry 1",
		"each turn, this creature connives",
	} {
		gs, src := newTriageGame(t, &triageBottomHat{})
		top := gs.Seats[0].Library[0]
		if resolveTriageResidual(gs, src, raw) {
			t.Fatalf("conditional/flavor-prefixed head must be refused: %q", raw)
		}
		if gs.Seats[0].Library[0] != top || len(gs.Seats[0].Graveyard) != 0 {
			t.Fatalf("refused body must not mutate state: %q", raw)
		}
	}
}

// A compound tail (the effect plus something else) is refused — executing only
// the recognized half would silently drop the rest.
func TestTriageResidual_CompoundAndUnknownBodiesRefused(t *testing.T) {
	for _, raw := range []string{
		"assistant exploits a creature, scry 2, then draw a card",
		"surveil 3 then recur creature",
		"target player investigates",
		"target attacking creature connives x, where x is the number of attacking creatures",
		"gift tapped fish",
		"<per-card:midnight_clock_upkeep_tick>",
		"",
	} {
		gs, src := newTriageGame(t, &triageBottomHat{})
		top := gs.Seats[0].Library[0]
		if resolveTriageResidual(gs, src, raw) {
			t.Fatalf("body must be refused: %q", raw)
		}
		if gs.Seats[0].Library[0] != top || len(gs.Seats[0].Graveyard) != 0 ||
			len(gs.Seats[0].Battlefield) != 1 {
			t.Fatalf("refused body must not mutate state: %q", raw)
		}
	}
}

func TestTriageResidual_NilInputsSafe(t *testing.T) {
	gs, src := newTriageGame(t, &GreedyHatStub{})
	if resolveTriageResidual(nil, src, "scry 2") {
		t.Fatal("nil GameState must report unhandled")
	}
	if resolveTriageResidual(gs, nil, "scry 2") {
		t.Fatal("nil source must report unhandled")
	}
}
