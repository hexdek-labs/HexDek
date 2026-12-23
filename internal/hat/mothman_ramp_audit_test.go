package hat

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestMothmanRampAudit_PrefersEarlyFarseekAndPaysForLibrary(t *testing.T) {
	gs := gameengine.NewGameStateSeeded(4, 265102, nil)
	player := gs.Seats[0]
	player.Life = 40
	player.CommanderNames = []string{"The Wise Mothman"}
	pilot := &YggdrasilHat{}
	thoughtThief := &gameengine.Card{Name: "Soaring Thought-Thief"}
	farseek := &gameengine.Card{Name: "Farseek"}
	if got := mothmanEarlyRamp(gs, 0, []*gameengine.Card{thoughtThief, farseek}); got != farseek {
		t.Fatal("early ramp should take priority over Thought-Thief")
	}
	library := &gameengine.Card{Name: "Sylvan Library", CMC: 2, ManaCostString: "{1}{G}"}
	player.Hand = []*gameengine.Card{library}
	tomb := &gameengine.Permanent{Card: &gameengine.Card{Name: "Overgrown Tomb", Types: []string{"land", "swamp", "forest"}}}
	player.Battlefield = []*gameengine.Permanent{
		{Card: &gameengine.Card{Name: "Scavenger Grounds", Types: []string{"land"}}},
		tomb,
	}
	if !pilot.ChooseEntryLifePayment(gs, 0, tomb, 2) {
		t.Fatal("Tomb should enter untapped when it enables turn-two Library")
	}
}
