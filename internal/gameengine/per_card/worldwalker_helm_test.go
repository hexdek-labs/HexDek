package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r6 g505 #566, #817, #1109: artifact tokens (Gremlins, Thopters, Sol
// Ring copies) were created with Worldwalker Helm out and no Map token ever
// came with them.

func mapTokens(gs *gameengine.GameState, seat int) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.IsToken() && p.Card != nil && p.Card.Name == "Map Token" {
			n++
		}
	}
	return n
}

func TestWorldwalkerHelm_ArtifactTokensComeWithAMap(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	addPerm(gs, 0, "Worldwalker Helm", "artifact")

	gameengine.CreateTreasureToken(gs, 0)
	if got := mapTokens(gs, 0); got != 1 {
		t.Fatalf("%d Maps after creating a Treasure, want 1", got)
	}
	// A nonartifact token: no Map.
	gameengine.CreateCreatureToken(gs, 0, "Zombie Token", []string{"creature", "zombie"}, 2, 2)
	if got := mapTokens(gs, 0); got != 1 {
		t.Fatalf("%d Maps after a nonartifact token, want still 1", got)
	}
	// An opponent's artifact token: no Map.
	gameengine.CreateTreasureToken(gs, 1)
	if got := mapTokens(gs, 0) + mapTokens(gs, 1); got != 1 {
		t.Fatalf("an opponent's Treasure made a Map (total %d, want 1)", got)
	}
	// A second artifact-token event: a second Map.
	gameengine.CreateClueToken(gs, 0)
	if got := mapTokens(gs, 0); got != 2 {
		t.Fatalf("%d Maps after a second artifact-token event, want 2", got)
	}
}
