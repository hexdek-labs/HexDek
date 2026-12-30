package gameengine

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// "If <this> would be put into a graveyard from anywhere, reveal it and
// shuffle it into its owner's library instead." Before, nothing read the
// static: Blightsteel Colossus shrunk to 0 toughness stayed in the
// graveyard.

func selfShuffleAST(name string) *gameast.CardAST {
	return &gameast.CardAST{Name: name, Abilities: []gameast.Ability{
		&gameast.Keyword{Name: "indestructible"},
		&gameast.Static{Modification: &gameast.Modification{ModKind: "if_intervening_tail", Args: []interface{}{
			&gameast.Modification{ModKind: "this_would_zone_change", Args: []interface{}{"die_anywhere"}},
			"reveal ~ and shuffle it into its owner's library instead",
		}}, Raw: "if ~ would be put into a graveyard from anywhere, reveal ~ and shuffle it into its owner's library instead"},
	}}
}

func TestSelfShuffle_BlightsteelZeroToughnessGoesToLibrary(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(9)), nil)
	for i := 0; i < 20; i++ {
		gs.Seats[1].Library = append(gs.Seats[1].Library, &Card{Name: "Wastes", Owner: 1, Types: []string{"land"}})
	}
	colossus := addBattlefieldWithAST(gs, 1, "Blightsteel Colossus", 11, 11, selfShuffleAST("Blightsteel Colossus"), "artifact", "creature")
	colossus.Modifications = append(colossus.Modifications, Modification{Power: -13, Toughness: -13, Duration: "until_end_of_turn", Timestamp: gs.NextTimestamp()})
	gs.InvalidateCharacteristicsCache()
	StateBasedActions(gs)

	if onBattlefield(gs, colossus) {
		t.Fatalf("Blightsteel Colossus at -2 toughness should leave the battlefield")
	}
	if cardIn(gs.Seats[1].Graveyard, colossus.Card) {
		t.Fatalf("Blightsteel Colossus went to the graveyard; it should be shuffled into the library")
	}
	if !cardIn(gs.Seats[1].Library, colossus.Card) || len(gs.Seats[1].Library) != 21 {
		t.Fatalf("Blightsteel Colossus should be in its owner's library (21 cards), got %d, in=%v", len(gs.Seats[1].Library), cardIn(gs.Seats[1].Library, colossus.Card))
	}
}

// Sibling (not on the benchmark): Darksteel Colossus discarded from the hand
// is shuffled into the library too ("from anywhere").
func TestSelfShuffle_DarksteelColossusDiscardedGoesToLibrary(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(9)), nil)
	card := &Card{Name: "Darksteel Colossus", Owner: 3, Types: []string{"artifact", "creature"}, AST: selfShuffleAST("Darksteel Colossus")}
	gs.Seats[3].Hand = append(gs.Seats[3].Hand, card)
	DiscardCard(gs, card, 3)
	if cardIn(gs.Seats[3].Graveyard, card) || cardIn(gs.Seats[3].Hand, card) {
		t.Fatalf("discarded Darksteel Colossus should not be in the graveyard or hand")
	}
	if !cardIn(gs.Seats[3].Library, card) {
		t.Fatalf("discarded Darksteel Colossus should be shuffled into its owner's library")
	}
}

// A card without the text still goes to the graveyard.
func TestSelfShuffle_PlainCardStillGoesToGraveyard(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(9)), nil)
	card := &Card{Name: "Craw Wurm", Owner: 2, Types: []string{"creature"}}
	gs.Seats[2].Hand = append(gs.Seats[2].Hand, card)
	DiscardCard(gs, card, 2)
	if !cardIn(gs.Seats[2].Graveyard, card) {
		t.Fatalf("Craw Wurm should be in the graveyard")
	}
}
