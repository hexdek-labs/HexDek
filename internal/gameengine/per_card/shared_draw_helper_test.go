package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestRhysticStudy_RespectsNarsetDrawLimit(t *testing.T) {
	gs := newGame(t, 2)
	gs.Active = 1
	giveUnlessPayAST(t, addPerm(gs, 0, "Rhystic Study", "enchantment"))
	narset := addPerm(gs, 1, "Narset, Parter of Veils", "planeswalker")
	gameengine.InvokeETBHook(gs, narset)
	addLibrary(gs, 0, "First card", "Second card")

	// Seat 1 has no mana, so it can't pay the tax.
	cast := func() {
		spell := addCard(gs, 1, "Ponder", "sorcery")
		gs.Seats[1].Hand = append(gs.Seats[1].Hand, spell)
		if err := gameengine.CastSpell(gs, 1, spell, nil); err != nil {
			t.Fatalf("CastSpell: %v", err)
		}
		gameengine.DrainStack(gs)
	}
	cast()
	seat := gs.Seats[0]
	if len(seat.Hand) != 1 || seat.Hand[0].DisplayName() != "First card" {
		t.Fatalf("Rhystic Study should draw the first card, got %v", handNames(seat.Hand))
	}

	cast()
	if len(seat.Hand) != 1 || len(seat.Library) != 1 || seat.Library[0].DisplayName() != "Second card" {
		t.Fatalf("Narset should prevent the second draw: hand=%v, library=%v", handNames(seat.Hand), handNames(seat.Library))
	}
}
