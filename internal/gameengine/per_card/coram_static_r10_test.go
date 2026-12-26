package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r10 g901: Coram, the Undertaker ("Coram gets +X/+0, where X is the
// greatest power among creature cards in all graveyards") blocked twice
// with an 8/8 creature card in a graveyard and dealt no combat damage: the
// +X/+0 was applied only by its attack trigger, never as a static.
func coramR10Game(t *testing.T) (*gameengine.GameState, *gameengine.Permanent) {
	t.Helper()
	gs := newGame(t, 4)
	gs.Turn, gs.Active = 5, 1
	coram := &gameengine.Permanent{
		Card:       &gameengine.Card{Name: "Coram, the Undertaker", Owner: 0, Types: []string{"legendary", "creature", "human", "warrior"}, BasePower: 0, BaseToughness: 5, CMC: 4},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(),
		Flags: map[string]int{}, Counters: map[string]int{},
	}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, coram)
	gs.Seats[2].Graveyard = append(gs.Seats[2].Graveyard,
		&gameengine.Card{Name: "Moldgraf Monstrosity", Owner: 2, Types: []string{"creature", "insect"}, BasePower: 8, BaseToughness: 8, CMC: 6})
	for i, s := range gs.Seats {
		for j := 0; j < 3; j++ {
			s.Library = append(s.Library, &gameengine.Card{Name: "Forest", Owner: i, Types: []string{"basic", "land", "forest"}})
		}
	}
	gameengine.InvokeETBHook(gs, coram)
	gs.InvalidateCharacteristicsCache()
	return gs, coram
}

func TestCoramR10_StaticPowerAppliesWhenNotAttacking(t *testing.T) {
	gs, coram := coramR10Game(t)
	if p := gs.PowerOf(coram); p != 8 {
		t.Fatalf("Coram's power is %d out of combat, want 8", p)
	}
	// It tracks the graveyards.
	gs.Seats[2].Graveyard = nil
	gs.InvalidateCharacteristicsCache()
	if p := gs.PowerOf(coram); p != 0 {
		t.Fatalf("Coram's power is %d with no creature cards in graveyards, want 0", p)
	}
}

func TestCoramR10_AttackDoesNotAddItAgain(t *testing.T) {
	gs, coram := coramR10Game(t)
	gs.Active = 0
	coramAttackTrigger(gs, coram, map[string]interface{}{"attacker_perm": coram})
	gs.InvalidateCharacteristicsCache()
	if p := gs.PowerOf(coram); p != 8 {
		t.Fatalf("Coram's power is %d after attacking, want 8 (no double count)", p)
	}
}
