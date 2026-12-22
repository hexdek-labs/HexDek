package hat

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestMothmanFalloutAudit_ReservesEnoughManaForTheWipe(t *testing.T) {
	gs := gameengine.NewGameStateSeeded(4, 265102, nil)
	gs.Seats[0].CommanderNames = []string{"The Wise Mothman"}
	gs.Seats[1].Battlefield = []*gameengine.Permanent{{
		Controller: 1, Card: &gameengine.Card{Name: "Threat", Types: []string{"creature"}, BasePower: 4, BaseToughness: 4},
	}}
	fallout := &gameengine.Card{Name: "Nuclear Fallout", CMC: 2, ManaCostString: "{X}{B}{B}"}
	farseek := &gameengine.Card{Name: "Farseek", CMC: 2, ManaCostString: "{1}{G}"}
	pilot := NewYggdrasilHatWithNoise(nil, 0, 0)
	gameengine.AddMana(gs, gs.Seats[0], "B", 2, "Swamps")
	gameengine.AddMana(gs, gs.Seats[0], "G", 2, "Forests")
	if choice := pilot.ChooseCastFromHand(gs, 0, []*gameengine.Card{farseek, fallout}); choice != fallout {
		t.Fatal("the pilot should address the board before spending the wipe mana on ramp")
	}
	if got := pilot.ChooseX(gs, 0, fallout, 2); got != 2 {
		t.Fatalf("choose X = %d, want 2", got)
	}
	gs.Seats[0].Mana.G = 0
	gs.Seats[0].ManaPool = 2
	if choice := pilot.ChooseCastFromHand(gs, 0, []*gameengine.Card{fallout}); choice != nil {
		t.Fatal("the pilot should hold a wipe when X is unaffordable")
	}
}
