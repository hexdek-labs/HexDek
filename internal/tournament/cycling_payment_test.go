package tournament

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

type endStepCyclingTestHat struct {
	*hat.YggdrasilHat
	card *gameengine.Card
}

func (h *endStepCyclingTestHat) ChooseEndStepCycling(*gameengine.GameState, int) *gameengine.Card {
	return h.card
}

func TestCyclingPayment_EndStepPlansBlackMana(t *testing.T) {
	gs := gameengine.NewGameStateSeeded(4, 265102, nil)
	gs.Active, gs.Phase, gs.Step = 0, "ending", "end_step"
	player := gs.Seats[1]
	card := &gameengine.Card{Name: "Barren Moor", Owner: 1, Types: []string{"land"},
		AST: &gameast.CardAST{Abilities: []gameast.Ability{
			&gameast.Keyword{Name: "cycling", Args: []interface{}{"{B}"}},
		}}}
	player.Hat = &endStepCyclingTestHat{YggdrasilHat: hat.NewYggdrasilHatWithNoise(nil, 0, 0), card: card}
	player.Hand = []*gameengine.Card{card}
	player.Library = []*gameengine.Card{{Name: "Next card", Owner: 1}}
	island := &gameengine.Permanent{Card: &gameengine.Card{Name: "Island", Owner: 1, Types: []string{"land", "island"}}, Controller: 1}
	swamp := &gameengine.Permanent{Card: &gameengine.Card{Name: "Swamp", Owner: 1, Types: []string{"land", "swamp"}}, Controller: 1}
	player.Battlefield = []*gameengine.Permanent{island, swamp}

	if reserve := reservedCyclingLand(gs, player); reserve != swamp {
		t.Fatal("the cycling reservation must hold the Swamp")
	}
	runEndStepCycling(gs)
	if island.Tapped || !swamp.Tapped || len(player.Hand) != 1 || player.Hand[0].DisplayName() != "Next card" {
		t.Fatalf("expected only the Swamp to fund cycling, hand=%v", player.Hand)
	}
}
