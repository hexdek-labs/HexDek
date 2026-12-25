package gameengine

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r5 g405: Tireless Provisioner's "create a Food token or a Treasure
// token" exports as CreateToken{types: ["food token or a treasure"]} and the
// engine minted a nameless "food token or a treasure Token" with no artifact
// type and no ability. Structured CreateToken nodes naming a predefined
// artifact token ("treasure", "food", ...) are minted as that token.

func predefTokenGame() (*GameState, *Permanent) {
	gs := NewGameState(2, rand.New(rand.NewSource(9)), nil)
	gs.Turn, gs.Active = 3, 0
	src := addBattlefield(gs, 0, "Token Maker", 1, 1, "creature")
	return gs, src
}

func namedTokens(gs *GameState, seat int, name string) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.IsToken() && p.Card != nil && p.Card.Name == name {
			n++
		}
	}
	return n
}

func TestCreateToken_FoodOrTreasureChoiceMakesARealToken(t *testing.T) {
	gs, src := predefTokenGame()
	resolveCreateToken(gs, src, &gameast.CreateToken{
		Count: gameast.NumberOrRef{IsInt: true, Int: 1},
		Types: []string{"food token or a treasure"},
	})
	food, treasure := namedTokens(gs, 0, "Food Token"), namedTokens(gs, 0, "Treasure Token")
	if food+treasure != 1 {
		t.Fatalf("made %d Food and %d Treasure tokens, want exactly one of them; battlefield=%d", food, treasure, len(gs.Seats[0].Battlefield))
	}
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() && !p.IsArtifact() {
			t.Fatalf("token %q is not an artifact", p.Card.Name)
		}
	}
	if gs.Seats[0].Turn.TokensCreated != 1 {
		t.Fatalf("TokensCreated=%d, want 1", gs.Seats[0].Turn.TokensCreated)
	}
}

func TestCreateToken_StructuredTreasureIsATreasure(t *testing.T) {
	gs, src := predefTokenGame()
	resolveCreateToken(gs, src, &gameast.CreateToken{
		Count: gameast.NumberOrRef{IsInt: true, Int: 2},
		Types: []string{"treasure"},
	})
	if got := namedTokens(gs, 0, "Treasure Token"); got != 2 {
		t.Fatalf("%d Treasure Tokens, want 2", got)
	}
}
