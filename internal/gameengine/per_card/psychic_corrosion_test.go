package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestPsychicCorrosion_MillsEachOpponentOncePerDraw(t *testing.T) {
	gs := newGame(t, 3)
	gs.EventPolicy = gameengine.EventLogFull
	corrosion := addPerm(gs, 0, "Psychic Corrosion", "enchantment")
	corrosion.Card.AST = &gameast.CardAST{
		Name: "Psychic Corrosion",
		Abilities: []gameast.Ability{
			&gameast.Triggered{
				Trigger: gameast.Trigger{Event: "card_drawn"},
				Effect:  &gameast.Mill{Count: *gameast.NumInt(2)},
				Raw:     "whenever you draw a card, each opponent mills two cards.",
			},
		},
	}
	addLibrary(gs, 0, "A", "B", "C", "D")
	addLibrary(gs, 1, "E", "F", "G", "H", "I", "J")
	addLibrary(gs, 2, "K", "L", "M", "N", "O", "P")

	gameengine.DrawN(gs, 1, 1, corrosion)
	gameengine.MoveCard(gs, gs.Seats[0].Library[0], 0, "library", "hand", "put_into_hand")
	gameengine.DrawN(gs, 0, 2, corrosion)

	batches := 0
	for _, ev := range gs.EventLog {
		if ev.Kind == "mill_batch" && ev.Source == "Psychic Corrosion" {
			batches++
			if ev.Amount != 4 || ev.Details["resolution_stack_id"] == nil {
				t.Errorf("expected a stack-attributed four-card mill batch, got %+v", ev)
			}
		}
	}
	if batches != 2 || len(gs.Seats[1].Graveyard) != 4 || len(gs.Seats[2].Graveyard) != 4 ||
		len(gs.Seats[0].Graveyard) != 0 {
		t.Errorf("batches=%d, graveyard counts=%d/%d/%d, want 2 and 0/4/4", batches,
			len(gs.Seats[0].Graveyard), len(gs.Seats[1].Graveyard), len(gs.Seats[2].Graveyard))
	}
}
