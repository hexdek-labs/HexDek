package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestFracturedSanityCycling_MillsBeforeDraw(t *testing.T) {
	gs := newGame(t, 3)
	gs.EventPolicy = gameengine.EventLogFull
	gs.Phase, gs.Step = "main", "precombat_main"
	for seat := 0; seat < 3; seat++ {
		addLibrary(gs, seat, "A", "B", "C", "D", "E")
	}
	card := addCard(gs, 0, "Fractured Sanity", "sorcery")
	card.AST = &gameast.CardAST{Abilities: []gameast.Ability{
		&gameast.Keyword{Name: "cycling", Args: []interface{}{"{1}{U}"}},
	}}
	gs.Seats[0].Hand = []*gameengine.Card{card}
	gameengine.AddMana(gs, gs.Seats[0], "U", 1, "Island")
	gameengine.AddMana(gs, gs.Seats[0], "C", 1, "Test land")

	if err := gameengine.ActivateCycling(gs, 0, card); err != nil {
		t.Fatal(err)
	}
	millEvent, drawEvent := -1, -1
	for index, event := range gs.EventLog {
		if event.Source != "Fractured Sanity" {
			continue
		}
		if event.Kind == "mill_batch" {
			millEvent = index
		}
		if event.Kind == "draw" {
			drawEvent = index
		}
	}
	if millEvent < 0 || drawEvent <= millEvent {
		t.Fatalf("expected the mill trigger before the cycling draw, got %d and %d", millEvent, drawEvent)
	}
	first, second := gs.Seats[1].Turn.Milled, gs.Seats[2].Turn.Milled
	hand := len(gs.Seats[0].Hand)
	if first != 4 || second != 4 || hand != 1 {
		t.Fatalf("cycling milled %d/%d and ended with %d cards in hand; want 4/4 and 1", first, second, hand)
	}
}
