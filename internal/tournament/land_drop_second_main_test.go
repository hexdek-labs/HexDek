package tournament

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// A land drawn after the first main phase (The One Ring, a cantrip, a
// combat trigger) was never played: land drops happened only at the start
// of the precombat main phase, so the turn ended with a playable land in
// hand (MAS full games: no_land, the most common mistake after bad
// attacks). Four seats.
func landDropGame(h gameengine.Hat) *gameengine.GameState {
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(7)), nil)
	gs.Active, gs.Turn = 0, 9
	gs.Phase, gs.Step = "main", "postcombat_main"
	for i, s := range gs.Seats {
		s.Hat = &hat.GreedyHat{}
		s.Library = []*gameengine.Card{{Name: "Library Card", Owner: i}}
	}
	gs.Seats[0].Hat = h
	gs.Seats[0].Hand = []*gameengine.Card{{Name: "Forest", Owner: 0, Types: []string{"basic", "land", "forest"}, TypeLine: "basic land — forest"}}
	return gs
}

func landOnBattlefield(gs *gameengine.GameState) bool {
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card.Name == "Forest" {
			return true
		}
	}
	return false
}

func TestLandDropSecondMain_Greedy(t *testing.T) {
	gs := landDropGame(&hat.GreedyHat{})
	runMainPhase(gs, 0, false)
	if !landOnBattlefield(gs) {
		t.Fatal("the land drop is still open in the second main phase: the Forest is played")
	}
}

func TestLandDropSecondMain_Yggdrasil(t *testing.T) {
	gs := landDropGame(hat.NewYggdrasilHatWithNoise(nil, 50, 0))
	runMainPhase(gs, 0, false)
	if !landOnBattlefield(gs) {
		t.Fatal("Yggdrasil plays the Forest in its second main phase")
	}
	gs2 := landDropGame(&hat.GreedyHat{})
	SetLandsPlayedThisTurn(gs2, 0, 1)
	runMainPhase(gs2, 0, false)
	if landOnBattlefield(gs2) {
		t.Fatal("with the land drop used, no second land")
	}
}
