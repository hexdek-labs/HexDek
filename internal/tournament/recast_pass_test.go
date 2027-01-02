package tournament

import (
	"testing"
	"time"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// Phyrexian Altar + Gravecrawler + Zulaport Cutthroat: sacrifice
// Gravecrawler for {B}, recast it from the graveyard with that mana (a
// Zombie is out), sacrifice it again; each death drains every opponent
// (MAS decision boards altar-*). The main phase cast before it activated,
// so the sacrificed creature was never recast. Four seats.
func recastLoopGame(t *testing.T, oppLife int) *gameengine.GameState {
	t.Helper()
	corpus, err := astload.Load("../../data/mas-benchmark/ci-ast-sample.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	zula, _ := corpus.Get("Zulaport Cutthroat")
	gs := gameengine.NewGameStateSeeded(4, 2212, nil)
	gs.Active, gs.Phase, gs.Step, gs.Turn = 0, "main", "precombat_main", 21
	for i := range gs.Seats {
		gs.Seats[i].Life = oppLife
		gs.Seats[i].Hat = hat.NewYggdrasilHatWithNoise(nil, 50, 0)
	}
	gs.Seats[0].Life = 40
	seat := gs.Seats[0]
	add := func(c *gameengine.Card) {
		seat.Battlefield = append(seat.Battlefield, &gameengine.Permanent{Card: c, Controller: 0, Owner: 0, Flags: map[string]int{}})
	}
	add(&gameengine.Card{Name: "Phyrexian Altar", Owner: 0, Types: []string{"artifact"},
		AST: &gameast.CardAST{Name: "Phyrexian Altar", Abilities: []gameast.Ability{&gameast.Activated{
			Cost:   gameast.Cost{Sacrifice: &gameast.Filter{Base: "creature", Quantifier: "one"}},
			Effect: &gameast.AddMana{AnyColorCount: 1}}}}})
	add(&gameengine.Card{Name: "Zulaport Cutthroat", Owner: 0, Types: []string{"creature", "human", "rogue", "ally"}, BasePower: 1, BaseToughness: 1, AST: zula})
	add(&gameengine.Card{Name: "Walking Corpse", Owner: 0, Types: []string{"creature", "zombie"}, TypeLine: "Creature — Zombie", BasePower: 2, BaseToughness: 2})
	add(&gameengine.Card{Name: "Gravecrawler", Owner: 0, Types: []string{"creature", "zombie"}, TypeLine: "Creature — Zombie", BasePower: 2, BaseToughness: 1, ManaCostString: "{B}", CMC: 1,
		AST: &gameast.CardAST{Name: "Gravecrawler", Abilities: []gameast.Ability{&gameast.Static{
			Modification: &gameast.Modification{ModKind: "cast_from_gy", Args: []interface{}{"you may cast this card from your graveyard as long as you control a zombie"}},
			Raw:          "you may cast this card from your graveyard as long as you control a zombie"}}}})
	return gs
}

// Over both main phases of the turn (3 extra passes each).
func TestRecastPass_LoopKillsTheTable(t *testing.T) {
	gs := recastLoopGame(t, 5)
	runMainPhase(gs, 0, true)
	gs.Step = "postcombat_main"
	runMainPhase(gs, 0, false)
	for s := 1; s < 4; s++ {
		if !gs.Seats[s].Lost {
			t.Fatalf("seat %d on 5 life survives: Gravecrawler was not recast and sacrificed again (life %d)", s, gs.Seats[s].Life)
		}
	}
}

// With every opponent on 100 life the loop can't finish: the main phase
// still ends, bounded by the recast cap (3 extra passes per main phase).
func TestRecastPass_BoundedWhenItCannotWin(t *testing.T) {
	gs := recastLoopGame(t, 100)
	start := time.Now()
	runMainPhase(gs, 0, true)
	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("the main phase took %v", d)
	}
	lost := 100 - gs.Seats[1].Life
	if lost > 3+maxRecastPasses+2 {
		t.Fatalf("opponent lost %d life: more loop iterations than the recast cap allows", lost)
	}
}
