package tournament

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Frontier Siege (Khans): "At the beginning of each of your main phases, add
// {G}{G}." One full turn has two main phases, so it must add mana exactly
// twice. Guards against firing precombat_main_controller from both
// FirePhaseTriggers and the tournament driver.
func TestTakeTurn_FrontierSiegeOncePerMainPhase(t *testing.T) {
	gs := gameengine.NewGameStateSeeded(4, 4101, nil)
	gs.Active = 0
	for i, seat := range gs.Seats {
		seat.Life = 40
		for range 10 {
			seat.Library = append(seat.Library, &gameengine.Card{Name: "Island", Owner: i, Types: []string{"land"}})
		}
	}
	gs.Seats[0].Battlefield = []*gameengine.Permanent{{
		Card:       &gameengine.Card{Name: "Frontier Siege", Types: []string{"enchantment"}},
		Controller: 0, Owner: 0,
		Counters: map[string]int{}, Flags: map[string]int{},
	}}
	takeTurnImpl(gs, nil)
	adds := 0
	for _, ev := range gs.EventLog {
		if ev.Source == "Frontier Siege" && ev.Seat == 0 && ev.Kind == "add_mana" {
			adds++
		}
	}
	if adds != 2 {
		t.Fatalf("Frontier Siege add_mana events in one turn = %d, want 2 (one per main phase)", adds)
	}
}
