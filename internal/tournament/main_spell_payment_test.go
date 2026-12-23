package tournament

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

type fixedLandCastTestHat struct {
	*hat.YggdrasilHat
	chosen *gameengine.Card
}

func (h *fixedLandCastTestHat) ChooseCastFromHand(_ *gameengine.GameState, _ int, spells []*gameengine.Card) *gameengine.Card {
	for _, spell := range spells {
		if spell == h.chosen {
			return spell
		}
	}
	return nil
}

func TestMainPhaseLandPayment_AssignsDualToConstrainedPip(t *testing.T) {
	gs := gameengine.NewGameStateSeeded(4, 265102, nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	seat := gs.Seats[0]
	spell := &gameengine.Card{
		Name: "Fixed cost probe", Types: []string{"sorcery"},
		CMC: 2, ManaCostString: "{U}{R}",
	}
	seat.Hand = []*gameengine.Card{spell}
	seat.Hat = &fixedLandCastTestHat{
		YggdrasilHat: hat.NewYggdrasilHatWithNoise(nil, 0, 0),
		chosen: spell,
	}
	seat.Battlefield = []*gameengine.Permanent{
		{Card: &gameengine.Card{Name: "Steam Vents", Types: []string{"land", "island", "mountain"}}},
		{Card: &gameengine.Card{Name: "Island", Types: []string{"land", "island"}}},
	}

	runMainPhase(gs, 0, false)

	if len(seat.Hand) != 0 || len(seat.Graveyard) != 1 || seat.Graveyard[0] != spell {
		t.Fatalf("expected the dual and Island to fund the spell, hand=%v graveyard=%v", seat.Hand, seat.Graveyard)
	}
}
