package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestAncientOneGroupedMill_UsesDiscardedManaValue(t *testing.T) {
	gs := newGame(t, 2)
	ancient := addPerm(gs, 0, "The Ancient One", "creature")
	ancient.Card.BasePower, ancient.Card.BaseToughness = 8, 8
	addPerm(gs, 0, "Bruvac the Grandiloquent", "enchantment")
	discarded := addCard(gs, 0, "Discard", "sorcery")
	discarded.CMC = 2
	gs.Seats[0].Hand = []*gameengine.Card{discarded}
	addLibrary(gs, 0, "Draw")
	addLibrary(gs, 1, "A", "B", "C", "D", "E")

	theAncientOneActivated(gs, ancient, 0, nil)

	if gs.Seats[0].Turn.Discarded != 1 {
		t.Fatal("the discarded card should go through the shared discard path")
	}
	if milled := gs.Seats[1].Turn.Milled; milled != 4 || len(gs.Seats[0].Hand) != 1 {
		t.Fatalf("milled %d, hand size %d; want 4 and 1", milled, len(gs.Seats[0].Hand))
	}
}
