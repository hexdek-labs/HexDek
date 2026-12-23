package tournament

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
	_ "github.com/hexdek/hexdek/internal/gameengine/per_card"
	"github.com/hexdek/hexdek/internal/hat"
)

// The turn driver called gameengine.FirePhaseTriggers — which already
// fans out the per_card "upkeep" / "draw_step" handlers — and THEN fired
// "upkeep_controller" / "draw_step_controller" itself. Both names normalize
// to the same canonical event, so every per_card upkeep and draw-step
// handler resolved twice per step: The One Ring drained 2x its burden
// counters, Phyrexian Arena drew two, and so on.

func doubleFireGame(t *testing.T) *gameengine.GameState {
	t.Helper()
	gs := gameengine.NewGameState(2, rand.New(rand.NewSource(7)), nil)
	gs.Seats[0].Hat = &hat.GreedyHat{}
	gs.Seats[1].Hat = &hat.GreedyHat{}
	gs.Turn = 3
	gs.Active = 0
	for s := 0; s < 2; s++ {
		for i := 0; i < 20; i++ {
			gs.Seats[s].Library = append(gs.Seats[s].Library, &gameengine.Card{
				Name: "Filler", Owner: s, Types: []string{"sorcery"}, CMC: 9,
			})
		}
	}
	return gs
}

func TestTurnDriver_OneRingUpkeepDrainsOnce(t *testing.T) {
	gs := doubleFireGame(t)
	ring := &gameengine.Permanent{
		Card:       &gameengine.Card{Name: "The One Ring", Owner: 0, Types: []string{"legendary", "artifact"}},
		Controller: 0, Owner: 0,
		Counters: map[string]int{"burden": 2},
		Flags:    map[string]int{},
		Tapped:   true, // keep the AI from activating it this turn
	}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, ring)
	TakeTurn(gs)
	// Untap step untaps the ring first; it may then be activated in main
	// phase, but the upkeep drain is what this pins.
	lost := 0
	for _, ev := range gs.EventLog {
		if ev.Kind == "life_change" || ev.Kind == "lose_life" {
			continue
		}
		if ev.Kind == "per_card_handler" && ev.Source == "The One Ring" {
			if slug, _ := ev.Details["slug"].(string); slug == "the_one_ring_upkeep" {
				lost++
			}
		}
	}
	if lost != 1 {
		t.Errorf("The One Ring's upkeep handler ran %d times in one upkeep, want 1", lost)
	}
}

func TestTurnDriver_NekusarDrawStepOnce(t *testing.T) {
	gs := doubleFireGame(t)
	nek := &gameengine.Permanent{
		Card: &gameengine.Card{Name: "Nekusar, the Mindrazer", Owner: 1,
			Types: []string{"legendary", "creature"}, BasePower: 2, BaseToughness: 4},
		Controller: 1, Owner: 1,
		Counters: map[string]int{}, Flags: map[string]int{},
	}
	gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, nek)
	TakeTurn(gs)
	n := 0
	for _, ev := range gs.EventLog {
		if ev.Kind == "per_card_handler" && ev.Source == "Nekusar, the Mindrazer" {
			if slug, _ := ev.Details["slug"].(string); slug == "nekusar_draw_step_extra" {
				n++
			}
		}
	}
	if n != 1 {
		t.Errorf("Nekusar's draw-step handler ran %d times in one draw step, want 1", n)
	}
}
