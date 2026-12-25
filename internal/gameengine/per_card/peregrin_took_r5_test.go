package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r5 g401/g405: Peregrin Took's "those tokens plus an additional Food
// token are created instead" never happened.

func foods(gs *gameengine.GameState, seat int) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.IsToken() && p.Card != nil && p.Card.Name == "Food Token" {
			n++
		}
	}
	return n
}

func TestPeregrinTook_OneExtraFoodPerCreationEvent(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	addPerm(gs, 0, "Peregrin Took", "creature", "legendary", "halfling")
	// Thirteen Zombies in one event: one extra Food, not thirteen.
	armyOfTheDamnedResolve(gs, &gameengine.StackItem{Controller: 0, Card: &gameengine.Card{Name: "Army of the Damned", Owner: 0}})
	if got := foods(gs, 0); got != 1 {
		t.Fatalf("%d Foods after one 13-token event, want 1", got)
	}
	// A second event: a second Food.
	woeStriderETB(gs, addPerm(gs, 0, "Woe Strider", "creature"))
	if got := foods(gs, 0); got != 2 {
		t.Fatalf("%d Foods after a second token event, want 2", got)
	}
	// Tokens created under an opponent's control: none.
	woeStriderETB(gs, addPerm(gs, 1, "Woe Strider", "creature"))
	if got := foods(gs, 0) + foods(gs, 1); got != 2 {
		t.Fatalf("an opponent's token made a Food (total %d, want 2)", got)
	}
}
