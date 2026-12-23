package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestTraumatizeGroupedMill_RoundsDownBeforeReplacement(t *testing.T) {
	gs := newGame(t, 3)
	addPerm(gs, 0, "Bruvac the Grandiloquent", "enchantment")
	addLibrary(gs, 1, "A", "B", "C", "D", "E", "F")
	addLibrary(gs, 2, "A", "B", "C", "D", "E")
	card := addCard(gs, 0, "Traumatize", "sorcery")
	traumatizeResolve(gs, &gameengine.StackItem{
		Card: card, Controller: 0, Targets: []gameengine.Target{{Kind: gameengine.TargetKindSeat, Seat: 2}},
	})
	if first, target := gs.Seats[1].Turn.Milled, gs.Seats[2].Turn.Milled; first != 0 || target != 4 {
		t.Fatalf("milled seats 1/2 by %d/%d, want 0/4", first, target)
	}
}
