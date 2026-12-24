package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestSphinxTutelage_RepeatsForTheOriginalTarget(t *testing.T) {
	gs := newGame(t, 3)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	source := addPerm(gs, 0, "Sphinx's Tutelage", "enchantment")
	addLibrary(gs, 0, "Draw")
	addLibrary(gs, 1, "Blue", "Blue black", "Red", "Green", "Extra")
	addLibrary(gs, 2, "Untouched")
	colors := [][]string{{"U"}, {"U", "B"}, {"R"}, {"G"}}
	for i, color := range colors {
		card := gs.Seats[1].Library[i]
		card.Colors = color
		card.Types = []string{"creature"}
	}
	gameengine.DrawN(gs, 0, 1, source)
	if a, b := gs.Seats[1].Turn.Milled, gs.Seats[2].Turn.Milled; a != 4 || b != 0 {
		t.Fatalf("milled %d/%d cards, want 4/0", a, b)
	}
}

func TestSphinxTutelage_ChecksWholeReplacementAdjustedBatch(t *testing.T) {
	for _, tc := range []struct {
		name        string
		cardType    string
		cardsMilled int
	}{
		{"Bruvac the Grandiloquent", "creature", 4},
		{"The Water Crystal", "artifact", 6},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gs := newGame(t, 3)
			gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
			source := addPerm(gs, 0, "Sphinx's Tutelage", "enchantment")
			replacement := addPerm(gs, 0, tc.name, tc.cardType)
			replacement.Card.BasePower, replacement.Card.BaseToughness = 1, 4
			addLibrary(gs, 0, "Draw")
			addLibrary(gs, 2, "Untouched")
			for i := 0; i < 2*tc.cardsMilled+1; i++ {
				addLibrary(gs, 1, "Test library card")
				gs.Seats[1].Library[i].Types = []string{"creature"}
			}

			// Only the final two cards of the enlarged first batch qualify.
			library := gs.Seats[1].Library
			library[tc.cardsMilled-2].Colors = []string{"U"}
			library[tc.cardsMilled-1].Colors = []string{"B", "U"}

			// The second batch has a single blue nonland, a blue land, and
			// colorless creatures. Neither the land nor a previous batch counts.
			library[tc.cardsMilled].Colors = []string{"U"}
			library[tc.cardsMilled+1].Colors = []string{"U"}
			library[tc.cardsMilled+1].Types = []string{"land"}

			gameengine.DrawN(gs, 0, 1, source)

			if got, want := gs.Seats[1].Turn.Milled, 2*tc.cardsMilled; got != want {
				t.Fatalf("milled %d cards, want %d across two modified instructions", got, want)
			}
			if len(gs.Seats[1].Library) != 1 || len(gs.Seats[2].Library) != 1 {
				t.Fatal("the second batch should stop the repeat and leave the other opponent untouched")
			}
		})
	}
}
