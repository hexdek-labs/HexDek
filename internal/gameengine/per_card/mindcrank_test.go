package per_card

import (
	"fmt"
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestMindcrank_QueuesMillForEachOpponentWhoLosesLife(t *testing.T) {
	gs := newGame(t, 4)
	addPerm(gs, 0, "Mindcrank", "artifact")
	for seat := range gs.Seats {
		for index := 0; index < 6; index++ {
			name := fmt.Sprintf("Library card %d-%d", seat, index)
			gs.Seats[seat].Library = append(gs.Seats[seat].Library, addCard(gs, seat, name, "land"))
		}
	}

	opened := gameengine.BeginTriggerBatch(gs)
	gameengine.LoseLife(gs, 2, 2, "Life loss")
	gameengine.DealDamage(gs, 3, 3, "Damage")
	gameengine.LoseLife(gs, 0, 1, "Controller's life loss")
	gameengine.GainLife(gs, 1, 1, "Life gain")
	for seat, player := range gs.Seats {
		if got := len(player.Graveyard); got != 0 {
			t.Errorf("seat %d milled %d before the batch closed", seat, got)
		}
	}
	gameengine.EndTriggerBatch(gs, opened)

	for seat, want := range []int{0, 0, 2, 3} {
		if got := len(gs.Seats[seat].Graveyard); got != want {
			t.Errorf("seat %d milled %d cards, want %d", seat, got, want)
		}
	}
	triggers := 0
	for _, event := range gs.EventLog {
		if event.Kind == "triggered_ability" && event.Source == "Mindcrank" {
			triggers++
		}
	}
	if triggers != 2 {
		t.Errorf("Mindcrank triggered %d times, want 2", triggers)
	}
}

func TestMindcrank_MillUsesReplacementPipeline(t *testing.T) {
	gs := newGame(t, 2)
	addPerm(gs, 0, "Mindcrank", "artifact")
	addPerm(gs, 0, "Bruvac the Grandiloquent", "creature", "legendary")
	gs.Seats[1].Library = []*gameengine.Card{
		addCard(gs, 1, "First", "land"),
		addCard(gs, 1, "Second", "land"),
		addCard(gs, 1, "Third", "land"),
	}

	gameengine.LoseLife(gs, 1, 1, "Life loss")

	if got := len(gs.Seats[1].Graveyard); got != 2 {
		t.Errorf("Mindcrank with Bruvac milled %d cards, want 2", got)
	}
}
