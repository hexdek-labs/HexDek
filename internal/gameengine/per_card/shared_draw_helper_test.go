package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestRhysticStudy_RespectsNarsetDrawLimit(t *testing.T) {
	gs := newGame(t, 2)
	gs.Active = 1
	addPerm(gs, 0, "Rhystic Study", "enchantment")
	narset := addPerm(gs, 1, "Narset, Parter of Veils", "planeswalker")
	gameengine.InvokeETBHook(gs, narset)
	addLibrary(gs, 0, "First card", "Second card")

	cast := map[string]interface{}{
		"caster_seat": 1,
		"spell_name":  "Ponder",
		"is_creature": false,
	}
	gameengine.FireCardTrigger(gs, "spell_cast_by_opponent", cast)
	seat := gs.Seats[0]
	if len(seat.Hand) != 1 || seat.Hand[0].DisplayName() != "First card" {
		t.Fatalf("Rhystic Study should draw the first card, got %v", handNames(seat.Hand))
	}

	gameengine.FireCardTrigger(gs, "spell_cast_by_opponent", cast)
	if len(seat.Hand) != 1 || len(seat.Library) != 1 || seat.Library[0].DisplayName() != "Second card" {
		t.Fatalf("Narset should prevent the second draw: hand=%v, library=%v", handNames(seat.Hand), handNames(seat.Library))
	}
}
