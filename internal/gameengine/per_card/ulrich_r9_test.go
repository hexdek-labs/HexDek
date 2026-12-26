package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r9 g803 #694: Ulrich of the Krallenhorde entered as its controller's
// only creature and no "target creature gets +4/+4" happened. The handler
// skipped Ulrich himself, a legal target.
func TestUlrichR9_ETBBuffsHimselfWhenAlone(t *testing.T) {
	gs := newGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 5, 2, "main", "precombat_main"
	opp := addPerm(gs, 3, "Grizzly Bears", "creature")
	opp.Card.BasePower, opp.Card.BaseToughness = 2, 2
	ulrich := addPerm(gs, 2, "Ulrich of the Krallenhorde", "legendary", "creature", "human", "werewolf")
	ulrich.Card.BasePower, ulrich.Card.BaseToughness = 4, 4
	gameengine.FirePermanentETBTriggers(gs, ulrich)
	gameengine.DrainStack(gs)
	if ulrich.Power() != 8 || ulrich.Toughness() != 8 {
		t.Fatalf("Ulrich is %d/%d after entering alone, want 8/8", ulrich.Power(), ulrich.Toughness())
	}
	if opp.Power() != 2 {
		t.Fatalf("Ulrich buffed an opponent's creature")
	}
}
