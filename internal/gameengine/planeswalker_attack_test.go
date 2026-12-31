package gameengine

import (
	"math/rand"
	"testing"
)

// Damage dealt to a planeswalker removes loyalty counters (CR 120.3c). It
// was marked like creature damage and the planeswalker never lost loyalty.
func pwGame(t *testing.T) *GameState {
	t.Helper()
	gs := NewGameState(4, rand.New(rand.NewSource(107)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	return gs
}

func addPlaneswalker(gs *GameState, seat int, name string, loyalty int) *Permanent {
	p := addBattlefield(gs, seat, name, 0, 0, "planeswalker")
	p.Counters["loyalty"] = loyalty
	return p
}

func TestPlaneswalkerDamage_RemovesLoyalty(t *testing.T) {
	gs := pwGame(t)
	elspeth := addPlaneswalker(gs, 1, "Elspeth, Sun's Champion", 4)
	shock := addBattlefield(gs, 0, "Prodigal Pyromancer", 1, 1, "creature")
	DealDamageByPermanent(gs, shock, elspeth, 3)
	StateBasedActions(gs)
	if elspeth.Counters["loyalty"] != 1 || elspeth.MarkedDamage != 0 {
		t.Fatalf("3 damage to a 4-loyalty planeswalker leaves 1 loyalty, got %d (marked %d)", elspeth.Counters["loyalty"], elspeth.MarkedDamage)
	}
	DealDamageByPermanent(gs, shock, elspeth, 2)
	StateBasedActions(gs)
	for _, p := range gs.Seats[1].Battlefield {
		if p == elspeth {
			t.Fatal("a planeswalker with no loyalty is put into the graveyard")
		}
	}
}

// Sibling (not on the benchmark): a planeswalker that is also a creature
// loses loyalty and keeps the damage marked (CR 120.3c, 120.3e); a later
// check does not remove the same damage again.
func TestPlaneswalkerDamage_CreaturePlaneswalker(t *testing.T) {
	gs := pwGame(t)
	gideon := addBattlefield(gs, 1, "Gideon Blackblade", 4, 4, "planeswalker", "creature")
	gideon.Counters["loyalty"] = 6
	src := addBattlefield(gs, 0, "Prodigal Pyromancer", 1, 1, "creature")
	DealDamageByPermanent(gs, src, gideon, 2)
	StateBasedActions(gs)
	StateBasedActions(gs)
	if gideon.Counters["loyalty"] != 4 || gideon.MarkedDamage != 2 {
		t.Fatalf("loyalty 6-2=4 and 2 damage marked, got loyalty %d marked %d", gideon.Counters["loyalty"], gideon.MarkedDamage)
	}
}
