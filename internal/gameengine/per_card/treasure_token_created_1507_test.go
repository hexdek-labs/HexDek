package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1507: CreateTreasureToken fired no token_created, so token-creation
// payoffs (Chatterfang, Stridehangar Automaton) never saw Treasures, unlike
// Clues / Food / Blood, which already fired it.

func TestTreasureTokenCreated_ObserverSeesTreasure(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	var seen []map[string]interface{}
	r := Global()
	r.OnTrigger("Lane15 Treasure Watcher", "token_created", func(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
		seen = append(seen, ctx)
	})
	defer Reset()
	addPerm(gs, 0, "Lane15 Treasure Watcher", "enchantment")
	gameengine.CreateTreasureToken(gs, 0)
	if len(seen) != 1 {
		t.Fatalf("token_created fired %d times for one Treasure, want 1", len(seen))
	}
	if seat, _ := seen[0]["controller_seat"].(int); seat != 0 {
		t.Fatalf("controller_seat=%v, want 0", seen[0]["controller_seat"])
	}
	types, _ := seen[0]["types"].([]string)
	if !containsStr(types, "treasure") {
		t.Fatalf("types=%v, want treasure", types)
	}
}

func TestTreasureTokenCreated_ChatterfangMakesASquirrel(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	fang := addPerm(gs, 0, "Chatterfang, Squirrel General", "creature", "legendary")
	withStaticText(fang, "if one or more tokens would be created under your control, those tokens plus that many 1/1 green squirrel creature tokens are created instead")
	gameengine.CreateTreasureToken(gs, 0)
	if got := len(tokensWith(gs, 0, "squirrel")); got != 1 {
		t.Fatalf("Chatterfang made %d Squirrels for a Treasure, want 1", got)
	}
	if got := len(tokensWith(gs, 0, "treasure")); got != 1 {
		t.Fatalf("%d Treasures, want 1", got)
	}
}

func containsStr(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}
