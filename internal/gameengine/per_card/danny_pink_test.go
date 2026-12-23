package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestDannyPink_DrawsOncePerCreatureOnFirstCounterEvent(t *testing.T) {
	gs := newGame(t, 2)
	early := addPerm(gs, 0, "Before Danny", "creature")
	ally := addPerm(gs, 0, "Ally", "creature")
	enemy := addPerm(gs, 1, "Enemy", "creature")
	for _, p := range []*gameengine.Permanent{early, ally, enemy} {
		p.Card.BasePower, p.Card.BaseToughness = 2, 2
	}
	addLibrary(gs, 0, "A", "B", "C", "D")
	gameengine.PutCountersTriggered(gs, early, "charge", 1, early)

	danny := addPerm(gs, 0, "Danny Pink", "creature")
	danny.Card.BasePower, danny.Card.BaseToughness = 4, 3
	gameengine.PutCountersTriggered(gs, early, "+1/+1", 1, danny)
	gameengine.PutCountersTriggered(gs, enemy, "+1/+1", 1, danny)
	gameengine.PutCountersTriggered(gs, ally, "+1/+1", 2, danny)
	gameengine.PutCountersTriggered(gs, ally, "charge", 1, danny)
	gameengine.PutCountersTriggered(gs, danny, "+1/+1", 1, danny)
	if got := len(gs.Seats[0].Hand); got != 2 {
		t.Fatalf("first turn drew %d cards, want one each for Ally and Danny", got)
	}

	gs.Turn++
	gameengine.PutCountersTriggered(gs, ally, "charge", 1, danny)
	if got := len(gs.Seats[0].Hand); got != 3 {
		t.Errorf("next turn hand size = %d, want a fresh draw from Ally", got)
	}
}
