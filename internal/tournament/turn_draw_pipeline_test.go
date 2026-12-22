package tournament

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestDrawTop_TriggersPsychicCorrosion(t *testing.T) {
	gs := gameengine.NewGameStateSeeded(4, 154101, nil)
	gs.Active = 1
	gs.Phase, gs.Step = "beginning", "draw"
	for i, seat := range gs.Seats {
		seat.Life = 40
		seat.Library = []*gameengine.Card{
			{Name: "Island", Owner: i, Types: []string{"land"}},
			{Name: "Forest", Owner: i, Types: []string{"land"}},
			{Name: "Swamp", Owner: i, Types: []string{"land"}},
		}
	}
	gs.Seats[1].Battlefield = []*gameengine.Permanent{{
		Card:       &gameengine.Card{Name: "Psychic Corrosion", Owner: 1, Types: []string{"enchantment"}},
		Controller: 1,
		Owner:      1,
	}}

	drawTop(gs, 1)

	if got := len(gs.Seats[1].Hand); got != 1 || gs.Seats[1].Hand[0].Name != "Island" {
		t.Fatalf("turn draw moved %d cards to hand, want the first card", got)
	}
	if got := gs.Seats[1].Turn.CardsDrawn; got != 1 {
		t.Errorf("draw step recorded %d cards drawn, want 1", got)
	}
	if gs.Flags["_suppress_first_draw_trigger_seat"] != 0 {
		t.Error("draw-step suppression marker leaked to subsequent draws")
	}

	batches := 0
	for _, ev := range gs.EventLog {
		if ev.Kind == "mill_batch" && ev.Source == "Psychic Corrosion" {
			batches++
			if ev.Amount != 6 || ev.Details["resolution_stack_id"] == nil {
				t.Errorf("expected a stack-attributed six-card mill batch, got %+v", ev)
			}
		}
	}
	if batches != 1 {
		t.Errorf("Psychic Corrosion produced %d mill batches, want 1", batches)
	}
	for i, seat := range gs.Seats {
		if i != 1 && len(seat.Graveyard) != 2 {
			t.Errorf("opponent seat %d milled %d cards, want 2", i, len(seat.Graveyard))
		}
	}
}
