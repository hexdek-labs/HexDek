package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestMindcrankBloodchiefAudit_ChainFinishesOrStopsAtEmptyLibrary(t *testing.T) {
	for _, tc := range []struct {
		name    string
		library []string
		life    int
		lost    bool
	}{
		{name: "repeat until opponent loses", library: []string{"A", "B", "C", "D"}, life: 5, lost: true},
		{name: "no card milled to continue", life: 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gs := newGame(t, 2)
			gs.Seats[1].Life = tc.life
			ascension := addPerm(gs, 0, "Bloodchief Ascension", "enchantment")
			ascension.Counters["quest"] = 3
			addPerm(gs, 0, "Mindcrank", "artifact")
			addLibrary(gs, 1, tc.library...)

			gameengine.LoseLife(gs, 1, 1, "Test starting life loss")
			gameengine.DrainStack(gs)

			opponent := gs.Seats[1]
			if opponent.Lost != tc.lost || gs.Flags["game_draw"] != 0 {
				t.Fatalf("opponent lost = %t and draw = %d, want lost = %t and no draw",
					opponent.Lost, gs.Flags["game_draw"], tc.lost)
			}
			if !tc.lost && (opponent.Life != tc.life-1 || len(gs.Stack) != 0) {
				t.Fatalf("empty-library chain should stop with life %d and empty stack, got %d and %d",
					tc.life-1, opponent.Life, len(gs.Stack))
			}
		})
	}
}
