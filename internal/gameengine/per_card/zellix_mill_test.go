package per_card

import (
	"slices"
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestZellixMill_OneHorrorPerPlayerWhoMillsCreatures(t *testing.T) {
	gs := newGame(t, 4)
	zellix := addPerm(gs, 0, "Zellix, Sanity Flayer", "creature", "legendary", "horror")
	zellix.Card.BasePower, zellix.Card.BaseToughness = 2, 3
	for seat, types := range [][]string{
		{"creature", "creature"},
		{"creature", "instant"},
		{"land", "sorcery"},
		{"creature", "creature"},
	} {
		for _, cardType := range types {
			gs.Seats[seat].Library = append(gs.Seats[seat].Library, addCard(gs, seat, "Milled "+cardType, cardType))
		}
	}

	opened := gameengine.BeginTriggerBatch(gs)
	gameengine.MillBatch(gs, []int{0, 1, 2, 3}, 2, nil)
	if got := len(gs.Seats[0].Battlefield); got != 1 {
		t.Errorf("battlefield has %d permanents before triggers resolve, want 1", got)
	}
	gameengine.EndTriggerBatch(gs, opened)

	triggers := 0
	for _, event := range gs.EventLog {
		if event.Kind == "triggered_ability" && event.Source == "Zellix, Sanity Flayer" {
			triggers++
		}
	}
	if triggers != 3 {
		t.Errorf("Hive Mind triggered %d times, want 3", triggers)
	}
	assertZellixHorrors(t, gs, 3)
}

func TestZellixMill_UsesTokenReplacementPipeline(t *testing.T) {
	gs := newGame(t, 2)
	zellix := addPerm(gs, 0, "Zellix, Sanity Flayer", "creature", "legendary", "horror")
	zellix.Card.BasePower, zellix.Card.BaseToughness = 2, 3
	doubler := addPerm(gs, 0, "Doubling Season", "enchantment")
	gameengine.RegisterReplacementsForPermanent(gs, doubler)
	gs.Seats[1].Library = []*gameengine.Card{addCard(gs, 1, "Milled creature", "creature")}

	gameengine.MillBatch(gs, []int{1}, 1, nil)

	assertZellixHorrors(t, gs, 2)
}

func assertZellixHorrors(t *testing.T, gs *gameengine.GameState, want int) {
	t.Helper()
	horrors := 0
	for _, perm := range gs.Seats[0].Battlefield {
		if !perm.IsToken() {
			continue
		}
		horrors++
		card := perm.Card
		if !gameengine.CardHasTypeExact(card, "horror") || !gameengine.CardHasTypeExact(card, "creature") ||
			card.BasePower != 1 || card.BaseToughness != 1 || !slices.Equal(card.Colors, []string{"B"}) {
			t.Errorf("unexpected Hive Mind token: %+v", card)
		}
	}
	if horrors != want {
		t.Errorf("got %d tokens, want %d black 1/1 Horror tokens", horrors, want)
	}
}
