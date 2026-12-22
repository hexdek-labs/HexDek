package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestAltarOfDementiaAudit_OneSacrificeAndGroupedMill(t *testing.T) {
	gs := newGame(t, 2)
	altar := addPerm(gs, 0, "Altar of Dementia", "artifact")
	victim := mothmanTestCreature(gs, 0, "Victim")
	mothman := mothmanTestCreature(gs, 0, "The Wise Mothman")
	gs.Seats[0].Hat = &mothmanTargetHat{preferred: []*gameengine.Permanent{mothman}}
	addLibrary(gs, 1, "A", "B", "C", "D")
	targets := []gameengine.Target{{Kind: gameengine.TargetKindSeat, Seat: 1}}

	if err := gameengine.ActivateAbility(gs, 0, altar, 0, targets); err != nil {
		t.Fatal(err)
	}
	if len(gs.Seats[0].Graveyard) != 1 || gs.Seats[0].Graveyard[0] != victim.Card {
		t.Fatal("expected the activation to consume only the selected creature")
	}
	if got := len(gs.Seats[1].Graveyard); got != 3 {
		t.Errorf("milled %d cards, want 3", got)
	}
	if got := mothmanTriggerCount(gs); got != 1 {
		t.Errorf("Mothman triggered %d times, want one for the instruction", got)
	}
}
