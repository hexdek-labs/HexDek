package gameengine

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// "Basic landcycling" searches for a basic land card. The search compared
// the whole phrase "basic land" with each single type word, so it never
// found anything (Ash Barrens fetched nothing).

func typecyclingCard(name, kw string, owner int) *Card {
	return &Card{Name: name, Owner: owner, Types: []string{"land"}, AST: &gameast.CardAST{Name: name, Abilities: []gameast.Ability{
		&gameast.Keyword{Name: kw, Args: []interface{}{"{1}"}, Raw: kw + " {1}"},
	}}}
}

func typecyclingGame(seat int) *GameState {
	gs := NewGameState(4, rand.New(rand.NewSource(29)), nil)
	gs.Active, gs.Phase, gs.Step = seat, "main", "precombat_main"
	gs.Seats[seat].Library = []*Card{
		{Name: "Craw Wurm", Owner: seat, Types: []string{"creature"}, TypeLine: "Creature — Wurm"},
		{Name: "Thespian's Stage", Owner: seat, Types: []string{"land"}, TypeLine: "Land"},
		{Name: "Island", Owner: seat, Types: []string{"basic", "land", "island"}, TypeLine: "Basic Land — Island"},
	}
	AddMana(gs, gs.Seats[seat], "C", 1, "probe")
	return gs
}

func handHasNamed(gs *GameState, seat int, name string) bool {
	for _, c := range gs.Seats[seat].Hand {
		if c.Name == name {
			return true
		}
	}
	return false
}

func TestTypecycling_BasicLandcyclingFindsBasic(t *testing.T) {
	gs := typecyclingGame(0)
	card := typecyclingCard("Ash Barrens", "basic landcycling", 0)
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	if err := ActivateCycling(gs, 0, card); err != nil {
		t.Fatalf("ActivateCycling: %v", err)
	}
	if !handHasNamed(gs, 0, "Island") || handHasNamed(gs, 0, "Thespian's Stage") {
		t.Fatalf("basic landcycling should fetch the basic Island, not the nonbasic land; hand=%v", gs.Seats[0].Hand)
	}
	if len(gs.Seats[0].Library) != 2 {
		t.Fatalf("library should be 2 after the search, got %d", len(gs.Seats[0].Library))
	}
}

// Sibling (not on the benchmark): Migratory Route's basic landcycling, and
// a one-word typecycling still works.
func TestTypecycling_SiblingsAndOneWord(t *testing.T) {
	gs := typecyclingGame(2)
	route := typecyclingCard("Migratory Route", "basic landcycling", 2)
	gs.Seats[2].Hand = append(gs.Seats[2].Hand, route)
	if err := ActivateCycling(gs, 2, route); err != nil {
		t.Fatalf("ActivateCycling: %v", err)
	}
	if !handHasNamed(gs, 2, "Island") {
		t.Fatalf("Migratory Route should fetch the Island")
	}
	gs = typecyclingGame(3)
	wurmcycler := typecyclingCard("Test Wurmcycler", "wurmcycling", 3)
	gs.Seats[3].Hand = append(gs.Seats[3].Hand, wurmcycler)
	if err := ActivateCycling(gs, 3, wurmcycler); err != nil {
		t.Fatalf("ActivateCycling: %v", err)
	}
	if !handHasNamed(gs, 3, "Craw Wurm") {
		t.Fatalf("wurmcycling should fetch Craw Wurm")
	}
}
