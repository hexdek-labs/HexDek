package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestFracturedSanity_GroupedMillUsesReplacements(t *testing.T) {
	gs := newGame(t, 4)
	bruvac := addPerm(gs, 0, "Bruvac the Grandiloquent", "creature", "legendary")
	bruvac.Card.BasePower, bruvac.Card.BaseToughness = 1, 4
	for seat := 1; seat < 4; seat++ {
		for range 30 {
			addLibrary(gs, seat, "Library card")
		}
	}

	card := addCard(gs, 0, "Fractured Sanity", "sorcery")
	gameengine.PushStackItem(gs, &gameengine.StackItem{Card: card, Controller: 0})
	gameengine.ResolveStackTop(gs)

	for seat := 1; seat < 4; seat++ {
		if got := 30 - len(gs.Seats[seat].Library); got != 28 {
			t.Errorf("seat %d milled %d cards with Bruvac, want 28", seat, got)
		}
	}
	batches := 0
	for _, event := range gs.EventLog {
		if event.Kind != "mill_batch" {
			continue
		}
		batches++
		if event.Seat != 0 || event.Source != "Fractured Sanity" || event.Amount != 84 {
			t.Errorf("unexpected grouped mill event: %+v", event)
		}
	}
	if batches != 1 {
		t.Errorf("Fractured Sanity published %d mill batches, want 1", batches)
	}
}
