package gameengine

import "testing"

// Tape r7 g605: with Academy Manufactor out, Food, Treasure and Clue were
// each created singly ("If you would create a Clue, Food, or Treasure
// token, instead create one of each").
func TestAcademyManufactor_OneOfEach(t *testing.T) {
	gs := newTestGame(t, 2)
	addBattlefield(gs, 0, "Academy Manufactor", 1, 3, "artifact", "creature", "assembly-worker")
	count := func(sub string) int {
		n := 0
		for _, p := range gs.Seats[0].Battlefield {
			if p.IsToken() && cardHasType(p.Card, sub) {
				n++
			}
		}
		return n
	}
	CreateTreasureToken(gs, 0)
	if count("treasure") != 1 || count("clue") != 1 || count("food") != 1 {
		t.Fatalf("after one Treasure: treasure=%d clue=%d food=%d, want 1 each", count("treasure"), count("clue"), count("food"))
	}
	addBattlefield(gs, 0, "Academy Manufactor", 1, 3, "artifact", "creature", "assembly-worker")
	CreateClueToken(gs, 0)
	// Two Manufactors: one of each, each replaced again -> three of each.
	if count("treasure") != 4 || count("clue") != 4 || count("food") != 4 {
		t.Fatalf("after a Clue with two Manufactors: treasure=%d clue=%d food=%d, want 4 each", count("treasure"), count("clue"), count("food"))
	}
	// An opponent's Clue is unaffected.
	CreateClueToken(gs, 1)
	if n := len(gs.Seats[1].Battlefield); n != 1 {
		t.Fatalf("opponent made %d tokens, want 1", n)
	}
}
