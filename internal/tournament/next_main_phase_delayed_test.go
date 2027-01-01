package tournament

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// The turn runner fires delayed triggers at the start of each main phase
// ("at the beginning of your next main phase", Mana Drain). Four seats.
func TestNextMainPhaseDelayed_TurnRunnerFires(t *testing.T) {
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(605)), nil)
	for i := range gs.Seats {
		for j := 0; j < 10; j++ {
			gs.Seats[i].Library = append(gs.Seats[i].Library, &gameengine.Card{Name: "Wastes", Owner: i, Types: []string{"basic", "land"}})
		}
	}
	gs.Turn, gs.Active = 3, 0
	fired := -1
	gs.RegisterDelayedTrigger(&gameengine.DelayedTrigger{TriggerAt: "your_next_main_phase", ControllerSeat: 1, OneShot: true,
		EffectFn: func(g *gameengine.GameState) { fired = g.Turn }})
	gs.Turn, gs.Active = 4, 1
	TakeTurn(gs)
	if fired != 4 {
		t.Fatalf("seat 1's main phase fires it, fired at turn %d", fired)
	}
}
