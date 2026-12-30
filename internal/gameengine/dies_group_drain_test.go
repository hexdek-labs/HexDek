package gameengine

import (
	"math/rand"
	"testing"
)

// A held "whenever one or more creatures die" trigger goes on the stack the
// next time a player would receive priority (CR 117.5). When the death had
// no stack item of its own (a sacrifice paid for a mana ability such as
// Ashnod's Altar), DrainStack saw an empty stack and returned, so the trigger
// stayed held: Morbid Opportunist drew nothing.

func diesGroupGame4(t *testing.T) *GameState {
	t.Helper()
	gs := NewGameState(4, rand.New(rand.NewSource(11)), nil)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	for s := range gs.Seats {
		for i := 0; i < 5; i++ {
			gs.Seats[s].Library = append(gs.Seats[s].Library, &Card{Name: "Swamp", Owner: s, Types: []string{"land"}})
		}
	}
	return gs
}

func TestDiesGroup_SacrificeForManaThenDrainResolvesHeldTrigger(t *testing.T) {
	gs := diesGroupGame4(t)
	addBattlefieldWithAST(gs, 0, "Morbid Opportunist", 1, 3, diesGroupAST(t, "Morbid Opportunist"), "creature", "human", "rogue")
	thopter := addCreature(gs, 0, "Ornithopter", 0, 2)
	elf := addCreature(gs, 0, "Llanowar Elves", 1, 1)
	hand := len(gs.Seats[0].Hand)

	SacrificePermanent(gs, thopter, "activation_cost")
	DrainStack(gs)
	if got := len(gs.Seats[0].Hand) - hand; got != 1 {
		t.Fatalf("Ornithopter sacrificed: drew %d, want 1", got)
	}
	SacrificePermanent(gs, elf, "activation_cost")
	DrainStack(gs)
	if got := len(gs.Seats[0].Hand) - hand; got != 1 {
		t.Fatalf("a second death the same turn: drew %d in total, want 1 (once each turn)", got)
	}
}

// Sibling (not on the benchmark): Homicide Investigator investigates for a
// sacrificed nontoken creature of its controller.
func TestDiesGroup_HomicideInvestigatorAfterSacrificeDrain(t *testing.T) {
	gs := diesGroupGame4(t)
	addBattlefieldWithAST(gs, 2, "Homicide Investigator", 2, 2, diesGroupAST(t, "Homicide Investigator"), "creature", "human", "detective")
	bear := addCreature(gs, 2, "Grizzly Bears", 2, 2)

	SacrificePermanent(gs, bear, "activation_cost")
	DrainStack(gs)
	clues := 0
	for _, p := range gs.Seats[2].Battlefield {
		if p.IsToken() && cardHasType(p.Card, "clue") {
			clues++
		}
	}
	if clues != 1 {
		t.Fatalf("Grizzly Bears sacrificed: %d Clues, want 1", clues)
	}
}
