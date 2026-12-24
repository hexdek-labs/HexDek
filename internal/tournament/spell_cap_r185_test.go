package tournament

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// #1189 — the AI's castable list must drop a spell a Rule of Law cap
// forbids, so the main-phase loop doesn't tap mana for a refused cast.
func TestBuildCastableList_RespectsSpellCap(t *testing.T) {
	gs := gameengine.NewGameState(2, rand.New(rand.NewSource(1189)), nil)
	gs.Turn, gs.Active = 1, 0
	gs.Phase, gs.Step = "precombat_main", ""
	gs.Seats[0].Hat = &hat.GreedyHat{}
	gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, &gameengine.Permanent{
		Card: &gameengine.Card{Name: "Rule of Law", Owner: 1, Types: []string{"enchantment"}, AST: &gameast.CardAST{
			Name: "Rule of Law", Abilities: []gameast.Ability{&gameast.Static{
				Modification: &gameast.Modification{ModKind: "cast_limit_one_per_turn", Args: []interface{}{"each_player"}},
				Raw:          "each player can't cast more than one spell each turn",
			}}}},
		Controller: 1, Owner: 1, Timestamp: gs.NextTimestamp(), Flags: map[string]int{}, Counters: map[string]int{},
	})
	spell := &gameengine.Card{Name: "Ponder Lite", Owner: 0, Types: []string{"sorcery"}, CMC: 1}
	gs.Seats[0].Hand = []*gameengine.Card{spell}
	gs.Seats[0].ManaPool = 3
	gameengine.EnsureTypedPool(gs.Seats[0])
	gs.Seats[0].Mana.Any = 3

	if n := len(buildCastableList(gs, 0)); n != 1 {
		t.Fatalf("castable before any spell this turn = %d, want 1", n)
	}
	gameengine.IncrementCastCount(gs, 0)
	if n := len(buildCastableList(gs, 0)); n != 0 {
		t.Fatalf("castable after one spell this turn under Rule of Law = %d, want 0", n)
	}
}
