package tournament

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestBlackMarketPhaseAudit_TriggersOnceInFirstMain(t *testing.T) {
	gs := gameengine.NewGameStateSeeded(4, 265102, nil)
	gs.Active = 0
	for i, seat := range gs.Seats {
		seat.Life = 40
		for range 15 {
			seat.Library = append(seat.Library, &gameengine.Card{Name: "Island", Owner: i, Types: []string{"land"}})
		}
	}
	gs.Seats[0].Battlefield = []*gameengine.Permanent{{
		Card: &gameengine.Card{Name: "Black Market Connections", Types: []string{"enchantment"}},
	}}
	takeTurnImpl(gs, nil)
	regularDraw, trigger, resolutions := -1, -1, 0
	for i, event := range gs.EventLog {
		if event.Kind == "draw" && event.Seat == 0 && event.Details["rule"] == "504.1" {
			regularDraw = i
		}
		if event.Kind == "per_card_handler" && event.Details["slug"] == "black_market_connections_trigger" {
			resolutions++
			trigger = i
			if event.Details["step"] != "precombat_main" {
				t.Errorf("Connections resolved in %v, want precombat_main", event.Details["step"])
			}
		}
	}
	if resolutions != 1 || regularDraw < 0 || trigger <= regularDraw {
		t.Fatalf("draw index=%d, trigger index=%d, resolutions=%d", regularDraw, trigger, resolutions)
	}
}
