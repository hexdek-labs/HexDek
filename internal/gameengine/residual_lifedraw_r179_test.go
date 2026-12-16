package gameengine

// r179 — card-draw / discard / life residual coverage.
//
// These cover resolveLifeDrawResidual, the handler for the draw/discard/life
// family of raw-text AST residuals. Before r179 the only arms in
// resolveResidualByText for this family were reResDrawXLoseX, reResDrawSeven
// (hardcoded to exactly 7) and reResDiscardDraw, so "draw a card" — the single
// highest-count unmatched residual text in the corpus — did nothing at all.
//
// Every test below was calibrated by stubbing its arm out and confirming red
// (see NOTES.md).

import (
	"math/rand"
	"testing"
)

func ldGame(t *testing.T) *GameState {
	t.Helper()
	return NewGameState(2, rand.New(rand.NewSource(7)), nil)
}

func ldSrc(seat int) *Permanent {
	return &Permanent{
		Card:       &Card{Name: "LD Source", Owner: seat, Types: []string{"creature"}},
		Controller: seat, Owner: seat,
		Counters: map[string]int{}, Flags: map[string]int{},
	}
}

func ldStockLibrary(gs *GameState, seat, n int) {
	lib := make([]*Card, 0, n)
	for i := 0; i < n; i++ {
		lib = append(lib, &Card{Name: "Lib" + string(rune('A'+i)), Owner: seat})
	}
	gs.Seats[seat].Library = lib
}

func ldStockHand(gs *GameState, seat, n int) {
	hand := make([]*Card, 0, n)
	for i := 0; i < n; i++ {
		hand = append(hand, &Card{Name: "Hand" + string(rune('A'+i)), Owner: seat})
	}
	gs.Seats[seat].Hand = hand
}

// --- draw N ---------------------------------------------------------------

func TestLifeDrawResidual_DrawN(t *testing.T) {
	cases := []struct {
		raw  string
		want int
	}{
		{"draw a card", 1},
		{"you draw a card", 1},
		{"draw a card instead", 1},
		{"draw two cards", 2},
		{"draw two cards instead", 2},
		{"you draw two cards", 2},
		{"draw three cards", 3},
		{"draw three cards instead", 3},
		{"you draw three cards", 3},
		{"draw an additional card", 1},
		{"draw two additional cards", 2},
		{"you may draw a card", 1},
		{"draw 2 cards", 2},
	}
	for _, tc := range cases {
		t.Run(tc.raw, func(t *testing.T) {
			gs := ldGame(t)
			ldStockLibrary(gs, 0, 10)
			if !resolveLifeDrawResidual(gs, ldSrc(0), tc.raw) {
				t.Fatalf("%q: not handled", tc.raw)
			}
			if got := len(gs.Seats[0].Hand); got != tc.want {
				t.Fatalf("%q: hand = %d, want %d", tc.raw, got, tc.want)
			}
			if got := len(gs.Seats[0].Library); got != 10-tc.want {
				t.Fatalf("%q: library = %d, want %d", tc.raw, got, 10-tc.want)
			}
		})
	}
}

// A draw from an empty library is NOT a no-op: it arms the §704 loss state via
// AttemptedEmptyDraw. The handler must still call gs.drawOne.
func TestLifeDrawResidual_DrawFromEmptyLibraryArmsLossState(t *testing.T) {
	gs := ldGame(t)
	gs.Seats[0].Library = nil
	if gs.Seats[0].AttemptedEmptyDraw {
		t.Fatalf("precondition: AttemptedEmptyDraw already set")
	}
	if !resolveLifeDrawResidual(gs, ldSrc(0), "draw a card") {
		t.Fatalf("mandatory draw from empty library must still report handled")
	}
	if !gs.Seats[0].AttemptedEmptyDraw {
		t.Fatalf("draw from empty library did not set AttemptedEmptyDraw")
	}
	if len(gs.Seats[0].Hand) != 0 {
		t.Fatalf("empty library draw manufactured a card")
	}
}

// Short library: "draw three cards" off a 1-card library draws the one card and
// arms the loss state for the two that failed.
func TestLifeDrawResidual_DrawNShortLibrary(t *testing.T) {
	gs := ldGame(t)
	ldStockLibrary(gs, 0, 1)
	if !resolveLifeDrawResidual(gs, ldSrc(0), "draw three cards") {
		t.Fatalf("not handled")
	}
	if len(gs.Seats[0].Hand) != 1 {
		t.Fatalf("hand = %d, want 1", len(gs.Seats[0].Hand))
	}
	if len(gs.Seats[0].Library) != 0 {
		t.Fatalf("library = %d, want 0", len(gs.Seats[0].Library))
	}
	if !gs.Seats[0].AttemptedEmptyDraw {
		t.Fatalf("short-library draw did not set AttemptedEmptyDraw")
	}
}

// The OPTIONAL draw declines on an empty library (taking it would arm the loss
// state for no benefit) and must report false so the node stays on the census
// instead of being counted as executed work.
func TestLifeDrawResidual_MayDrawDeclinesOnEmptyLibrary(t *testing.T) {
	gs := ldGame(t)
	gs.Seats[0].Library = nil
	if resolveLifeDrawResidual(gs, ldSrc(0), "you may draw a card") {
		t.Fatalf("optional draw off an empty library claimed a mutation it did not make")
	}
	if gs.Seats[0].AttemptedEmptyDraw {
		t.Fatalf("declined optional draw still armed the loss state")
	}
}

// Indeterminate counts must NOT be guessed.
func TestLifeDrawResidual_IndeterminateCountsUnhandled(t *testing.T) {
	unhandled := []string{
		"draw x cards",
		"you draw x cards",
		"draw that many cards",
		"you draw cards equal to the difference",
		"you gain that much life",
		"you gain life equal to its toughness",
		"draw a card, then transform this creature",
		"draw a card, then mill three cards",
		"discard any number of cards",
		"discard it",
		"you lose half your life",
	}
	for _, raw := range unhandled {
		t.Run(raw, func(t *testing.T) {
			gs := ldGame(t)
			ldStockLibrary(gs, 0, 10)
			ldStockHand(gs, 0, 3)
			before := len(gs.Seats[0].Hand)
			if resolveLifeDrawResidual(gs, ldSrc(0), raw) {
				t.Fatalf("%q: claimed handled; indeterminate/partial text must stay false", raw)
			}
			if len(gs.Seats[0].Hand) != before {
				t.Fatalf("%q: mutated state while reporting unhandled", raw)
			}
		})
	}
}

// --- life -----------------------------------------------------------------

func TestLifeDrawResidual_GainLife(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want int
	}{
		{"you gain 2 life", 2},
		{"you gain 4 life", 4},
		{"you gain 3 life", 3},
		{"you gain 1 life", 1},
		{"you gain 5 life", 5},
		{"you gain 6 life", 6},
		{"you gain 8 life instead", 8},
		{"you gain three life", 3},
	} {
		t.Run(tc.raw, func(t *testing.T) {
			gs := ldGame(t)
			start := gs.Seats[0].Life
			if !resolveLifeDrawResidual(gs, ldSrc(0), tc.raw) {
				t.Fatalf("%q: not handled", tc.raw)
			}
			if got := gs.Seats[0].Life - start; got != tc.want {
				t.Fatalf("%q: gained %d, want %d", tc.raw, got, tc.want)
			}
			// Routed through GainLife, so the per-turn accounting the
			// "whenever you gain life" payoffs read must be populated.
			if gs.Seats[0].Turn.LifeGained != tc.want {
				t.Fatalf("%q: Turn.LifeGained = %d, want %d (raw Life write?)",
					tc.raw, gs.Seats[0].Turn.LifeGained, tc.want)
			}
		})
	}
}

func TestLifeDrawResidual_LoseLife(t *testing.T) {
	gs := ldGame(t)
	start := gs.Seats[0].Life
	if !resolveLifeDrawResidual(gs, ldSrc(0), "you lose 2 life") {
		t.Fatalf("not handled")
	}
	if got := start - gs.Seats[0].Life; got != 2 {
		t.Fatalf("lost %d, want 2", got)
	}
	if gs.Seats[0].Turn.LifeLost != 2 {
		t.Fatalf("Turn.LifeLost = %d, want 2 (raw Life write?)", gs.Seats[0].Turn.LifeLost)
	}
}

func TestLifeDrawResidual_LoseHalfRoundedUp(t *testing.T) {
	gs := ldGame(t)
	gs.Seats[0].Life = 7
	if !resolveLifeDrawResidual(gs, ldSrc(0), "you lose half your life, rounded up") {
		t.Fatalf("not handled")
	}
	if gs.Seats[0].Life != 3 {
		t.Fatalf("life = %d, want 3 (7 - ceil(7/2))", gs.Seats[0].Life)
	}
}

func TestLifeDrawResidual_LoseAllBut(t *testing.T) {
	gs := ldGame(t)
	gs.Seats[0].Life = 31
	if !resolveLifeDrawResidual(gs, ldSrc(0), "you lose all but 1 life") {
		t.Fatalf("not handled")
	}
	if gs.Seats[0].Life != 1 {
		t.Fatalf("life = %d, want 1", gs.Seats[0].Life)
	}
	if gs.Seats[0].Turn.LifeLost != 30 {
		t.Fatalf("Turn.LifeLost = %d, want 30", gs.Seats[0].Turn.LifeLost)
	}
}

// --- discard ---------------------------------------------------------------

// Discard is from HAND, never the library top (the bug reResDiscardDraw used
// to carry).
func TestLifeDrawResidual_DiscardNFromHandNotLibrary(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want int
	}{
		{"discard a card", 1},
		{"discard two cards", 2},
		{"you discard a card", 1},
	} {
		t.Run(tc.raw, func(t *testing.T) {
			gs := ldGame(t)
			ldStockLibrary(gs, 0, 5)
			ldStockHand(gs, 0, 4)
			if !resolveLifeDrawResidual(gs, ldSrc(0), tc.raw) {
				t.Fatalf("%q: not handled", tc.raw)
			}
			if got := len(gs.Seats[0].Hand); got != 4-tc.want {
				t.Fatalf("%q: hand = %d, want %d", tc.raw, got, 4-tc.want)
			}
			if got := len(gs.Seats[0].Library); got != 5 {
				t.Fatalf("%q: library = %d, want 5 — discard must not mill", tc.raw, got)
			}
			if got := len(gs.Seats[0].Graveyard); got != tc.want {
				t.Fatalf("%q: graveyard = %d, want %d", tc.raw, got, tc.want)
			}
			for _, c := range gs.Seats[0].Graveyard {
				if c != nil && len(c.Name) >= 3 && c.Name[:3] == "Lib" {
					t.Fatalf("%q: discarded a LIBRARY card", tc.raw)
				}
			}
		})
	}
}

// An empty hand means no discard happened — nothing was mutated, so false.
func TestLifeDrawResidual_DiscardEmptyHandUnhandled(t *testing.T) {
	gs := ldGame(t)
	gs.Seats[0].Hand = nil
	if resolveLifeDrawResidual(gs, ldSrc(0), "discard a card") {
		t.Fatalf("discard with an empty hand claimed a mutation it did not make")
	}
}

func TestLifeDrawResidual_DiscardYourHand(t *testing.T) {
	gs := ldGame(t)
	ldStockLibrary(gs, 0, 5)
	ldStockHand(gs, 0, 4)
	if !resolveLifeDrawResidual(gs, ldSrc(0), "discard your hand") {
		t.Fatalf("not handled")
	}
	if len(gs.Seats[0].Hand) != 0 {
		t.Fatalf("hand = %d, want 0", len(gs.Seats[0].Hand))
	}
	if len(gs.Seats[0].Graveyard) != 4 {
		t.Fatalf("graveyard = %d, want 4", len(gs.Seats[0].Graveyard))
	}
	if len(gs.Seats[0].Library) != 5 {
		t.Fatalf("library = %d, want 5 — discard your hand must not mill", len(gs.Seats[0].Library))
	}
}

func TestLifeDrawResidual_DiscardHandThenDrawN(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want int
	}{
		{"discard your hand, then draw seven cards", 7},
		{"discard your hand and draw four cards", 4},
	} {
		t.Run(tc.raw, func(t *testing.T) {
			gs := ldGame(t)
			ldStockLibrary(gs, 0, 10)
			ldStockHand(gs, 0, 3)
			if !resolveLifeDrawResidual(gs, ldSrc(0), tc.raw) {
				t.Fatalf("%q: not handled", tc.raw)
			}
			if got := len(gs.Seats[0].Hand); got != tc.want {
				t.Fatalf("%q: hand = %d, want %d (fixed draw count, not hand size)", tc.raw, got, tc.want)
			}
			if got := len(gs.Seats[0].Graveyard); got != 3 {
				t.Fatalf("%q: graveyard = %d, want 3", tc.raw, got)
			}
			if got := len(gs.Seats[0].Library); got != 10-tc.want {
				t.Fatalf("%q: library = %d, want %d", tc.raw, got, 10-tc.want)
			}
		})
	}
}

// --- loot: draw N then discard M ------------------------------------------

func TestLifeDrawResidual_DrawThenDiscard(t *testing.T) {
	for _, tc := range []struct {
		raw           string
		draw, discard int
	}{
		{"draw a card, then discard a card", 1, 1},
		{"draw two cards, then discard one of them", 2, 1},
		{"draw three cards, then discard one of them", 3, 1},
		{"draw two cards. then you may discard two cards", 2, 2},
	} {
		t.Run(tc.raw, func(t *testing.T) {
			gs := ldGame(t)
			ldStockLibrary(gs, 0, 10)
			ldStockHand(gs, 0, 2)
			if !resolveLifeDrawResidual(gs, ldSrc(0), tc.raw) {
				t.Fatalf("%q: not handled", tc.raw)
			}
			wantHand := 2 + tc.draw - tc.discard
			if got := len(gs.Seats[0].Hand); got != wantHand {
				t.Fatalf("%q: hand = %d, want %d", tc.raw, got, wantHand)
			}
			if got := len(gs.Seats[0].Library); got != 10-tc.draw {
				t.Fatalf("%q: library = %d, want %d — the discard must not mill",
					tc.raw, got, 10-tc.draw)
			}
			if got := len(gs.Seats[0].Graveyard); got != tc.discard {
				t.Fatalf("%q: graveyard = %d, want %d", tc.raw, got, tc.discard)
			}
		})
	}
}

// "discard one of them" is restricted to the cards just drawn — it must not
// take an older card off the front of the hand.
func TestLifeDrawResidual_DiscardOfThemTakesADrawnCard(t *testing.T) {
	gs := ldGame(t)
	ldStockLibrary(gs, 0, 5)
	gs.Seats[0].Hand = []*Card{{Name: "KeepMe", Owner: 0}}
	if !resolveLifeDrawResidual(gs, ldSrc(0), "draw two cards, then discard one of them") {
		t.Fatalf("not handled")
	}
	if len(gs.Seats[0].Graveyard) != 1 {
		t.Fatalf("graveyard = %d, want 1", len(gs.Seats[0].Graveyard))
	}
	if gs.Seats[0].Graveyard[0].Name == "KeepMe" {
		t.Fatalf("discarded the pre-existing hand card instead of one of the drawn cards")
	}
	for _, c := range gs.Seats[0].Hand {
		if c != nil && c.Name == "KeepMe" {
			return
		}
	}
	t.Fatalf("KeepMe left the hand")
}

// Loot off an empty library: nothing is drawn, so nothing can be discarded
// "of them", and the loss state is armed.
func TestLifeDrawResidual_LootEmptyLibrary(t *testing.T) {
	gs := ldGame(t)
	gs.Seats[0].Library = nil
	gs.Seats[0].Hand = []*Card{{Name: "KeepMe", Owner: 0}}
	if !resolveLifeDrawResidual(gs, ldSrc(0), "draw two cards, then discard one of them") {
		t.Fatalf("not handled")
	}
	if !gs.Seats[0].AttemptedEmptyDraw {
		t.Fatalf("empty-library loot did not arm the loss state")
	}
	if len(gs.Seats[0].Graveyard) != 0 {
		t.Fatalf("graveyard = %d, want 0 — no card was drawn to discard",
			len(gs.Seats[0].Graveyard))
	}
	if len(gs.Seats[0].Hand) != 1 {
		t.Fatalf("hand = %d, want 1", len(gs.Seats[0].Hand))
	}
}

// --- draw then life-equal-to-hand-size ------------------------------------

func TestLifeDrawResidual_DrawThenHandSizeLife(t *testing.T) {
	for _, tc := range []struct {
		raw   string
		gain  bool
		delta int
	}{
		{"draw a card, then you lose life equal to the number of cards in your hand", false, -4},
		{"draw a card, then you gain life equal to the number of cards in your hand", true, 4},
	} {
		t.Run(tc.raw, func(t *testing.T) {
			gs := ldGame(t)
			ldStockLibrary(gs, 0, 5)
			ldStockHand(gs, 0, 3) // 3 + 1 drawn = 4
			start := gs.Seats[0].Life
			if !resolveLifeDrawResidual(gs, ldSrc(0), tc.raw) {
				t.Fatalf("%q: not handled", tc.raw)
			}
			if got := gs.Seats[0].Life - start; got != tc.delta {
				t.Fatalf("%q: life delta = %d, want %d", tc.raw, got, tc.delta)
			}
		})
	}
}

// --- boundary: no seat -----------------------------------------------------

func TestLifeDrawResidual_NilSourceUnhandled(t *testing.T) {
	gs := ldGame(t)
	if resolveLifeDrawResidual(gs, nil, "draw a card") {
		t.Fatalf("a nil source has no controller seat; must report unhandled")
	}
}
