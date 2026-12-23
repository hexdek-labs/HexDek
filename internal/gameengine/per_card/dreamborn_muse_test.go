package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestDreambornMuse_MillsActivePlayersHandSize(t *testing.T) {
	gs := newGame(t, 3)
	gs.Active, gs.Phase, gs.Step = 1, "beginning", "upkeep"
	muse := addPerm(gs, 0, "Dreamborn Muse", "creature")
	muse.Card.BasePower, muse.Card.BaseToughness = 2, 2
	for seat := 0; seat < 3; seat++ {
		addLibrary(gs, seat, "A", "B", "C", "D", "E")
	}
	for _, name := range []string{"X", "Y", "Z"} {
		gs.Seats[1].Hand = append(gs.Seats[1].Hand, addCard(gs, 1, name))
	}

	gameengine.FirePhaseTriggers(gs, gs.Phase, gs.Step)

	if gs.Seats[0].Turn.Milled != 0 || gs.Seats[1].Turn.Milled != 3 || gs.Seats[2].Turn.Milled != 0 {
		t.Fatal("only the active player should mill by their hand size")
	}
}
