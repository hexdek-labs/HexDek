package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// The exporter writes "each opponent loses N life" (Gruesome Fate,
// Netherborn Phalanx) as Filter{base: each_opponent, quantifier: one}.
// "each" lives in the base, so every opponent is affected, not just the
// lowest-life one.
func TestEachOpponentBase_FansOutToEveryOpponent(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase = 3, 0, "main"
	src := addBattlefield(gs, 0, "Netherborn Phalanx", 2, 4, "creature")
	gs.Seats[2].Life = 30 // distinct lives: the old pick took only the lowest
	before := []int{gs.Seats[0].Life, gs.Seats[1].Life, gs.Seats[2].Life, gs.Seats[3].Life}
	ResolveEffect(gs, src, &gameast.LoseLife{
		Amount: *gameast.NumInt(2),
		Target: gameast.Filter{Base: "each_opponent", Quantifier: "one"},
	})
	for i, want := range []int{0, 2, 2, 2} {
		if got := before[i] - gs.Seats[i].Life; got != want {
			t.Errorf("seat %d lost %d, want %d", i, got, want)
		}
	}
}

func TestEachPlayerBase_FansOutToEveryPlayer(t *testing.T) {
	gs := newTestGame(t, 3)
	src := addBattlefield(gs, 0, "Src", 1, 1, "creature")
	ts := PickTarget(gs, src, gameast.Filter{Base: "each_player", Quantifier: "one"})
	if len(ts) != 3 {
		t.Fatalf("each_player picked %d seats, want 3", len(ts))
	}
	// A targeted "target opponent" is still a single pick.
	if ts := PickTarget(gs, src, gameast.Filter{Base: "opponent", Quantifier: "one", Targeted: true}); len(ts) != 1 {
		t.Fatalf("target opponent picked %d, want 1", len(ts))
	}
}
