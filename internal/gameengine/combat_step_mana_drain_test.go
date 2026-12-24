package gameengine

import (
	"math/rand"
	"testing"
)

// CR 106.4: every player's pool empties at the end of each step, including
// each combat step. Mana floated at beginning of combat must be gone by
// the time combat ends, whether or not anything attacks.
func TestCombatPhase_PoolEmptiesBetweenSteps(t *testing.T) {
	for _, attack := range []bool{false, true} {
		gs := NewGameState(2, rand.New(rand.NewSource(1)), nil)
		gs.Active = 0
		gs.Phase, gs.Step = "combat", "beginning_of_combat"
		if attack {
			addCreature(gs, 0, "Grizzly Bears", 2, 2)
		}
		AddMana(gs, gs.Seats[0], "R", 2, "test")
		AddMana(gs, gs.Seats[1], "U", 1, "test")

		CombatPhase(gs)

		for i, s := range gs.Seats {
			if s.Mana.Total() != 0 || s.ManaPool != 0 {
				t.Errorf("attack=%v seat %d: pool typed=%d legacy=%d after combat, want 0",
					attack, i, s.Mana.Total(), s.ManaPool)
			}
		}
	}
}
