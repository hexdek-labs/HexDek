package tournament

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestDrawPhaseAudit_SylvanLibraryResolvesOnce(t *testing.T) {
	gs := gameengine.NewGameStateSeeded(4, 265102, nil)
	gs.Active = 0
	for i, seat := range gs.Seats {
		seat.Life = 40
		for range 15 {
			seat.Library = append(seat.Library, &gameengine.Card{Name: "Island", Owner: i, Types: []string{"land"}})
		}
	}
	gs.Seats[0].Battlefield = []*gameengine.Permanent{{
		Card: &gameengine.Card{Name: "Sylvan Library", Types: []string{"enchantment"}},
	}}
	takeTurnImpl(gs, nil)
	resolutions := 0
	for _, event := range gs.EventLog {
		if event.Kind == "per_card_handler" && event.Details["slug"] == "sylvan_library_draw" {
			resolutions++
		}
	}
	if resolutions != 1 {
		t.Fatalf("Sylvan Library resolved %d times, want one", resolutions)
	}
}
