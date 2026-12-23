package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestWindfallDrawPipeline_RespectsNarset(t *testing.T) {
	gs := newGame(t, 2)
	gs.Active = 1
	narset := addPerm(gs, 1, "Narset, Parter of Veils", "planeswalker")
	gameengine.InvokeETBHook(gs, narset)
	addLibrary(gs, 0, "A", "B", "C", "D")
	addLibrary(gs, 1, "E", "F", "G", "H")
	gs.Seats[1].Hand = []*gameengine.Card{
		{Name: "Discard one", Owner: 1},
		{Name: "Discard two", Owner: 1},
		{Name: "Discard three", Owner: 1},
	}
	windfallResolve(gs, &gameengine.StackItem{
		Card: &gameengine.Card{Name: "Windfall", Owner: 1}, Controller: 1,
	})
	if got := len(gs.Seats[0].Hand); got != 1 {
		t.Fatalf("Narset's opponent drew %d cards, want 1", got)
	}
	if got := len(gs.Seats[1].Hand); got != 3 {
		t.Fatalf("Windfall's controller drew %d cards, want 3", got)
	}
}
