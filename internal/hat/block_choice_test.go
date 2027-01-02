package hat

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Blocking a 6/4 Craw Wurm. At 40 life a mana creature is not thrown in
// front of it (MAS decision board do-not-chump-early: Birds of Paradise);
// at 4 life, when something must block, it is the token and not the payoff
// for other deaths (block-with-the-token: Blood Artist blocked instead of
// the Saproling). Siblings off the benchmark: Llanowar Elves, Zulaport
// Cutthroat. Four seats.
func blockGame(t *testing.T, life int) (*gameengine.GameState, *gameengine.Permanent) {
	t.Helper()
	gs := newTestGame(t, 4)
	gs.Active, gs.Phase, gs.Step, gs.Turn = 1, "combat", "declare_blockers", 21
	gs.Seats[0].Life = life
	wurm := &gameengine.Permanent{Card: &gameengine.Card{Name: "Craw Wurm", Owner: 1, Types: []string{"creature"}, BasePower: 6, BaseToughness: 4},
		Controller: 1, Owner: 1, Flags: map[string]int{}}
	gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, wurm)
	return gs, wurm
}

func addBlocker(gs *gameengine.GameState, c *gameengine.Card) *gameengine.Permanent {
	p := &gameengine.Permanent{Card: c, Controller: 0, Owner: 0, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, p)
	return p
}

func TestBlockChoice_NoManaCreatureChumpAtFortyLife(t *testing.T) {
	gs, wurm := blockGame(t, 40)
	addBlocker(gs, &gameengine.Card{Name: "Llanowar Elves", Owner: 0, Types: []string{"creature"}, BasePower: 1, BaseToughness: 1,
		AST: &gameast.CardAST{Name: "Llanowar Elves", Abilities: []gameast.Ability{&gameast.Activated{Cost: gameast.Cost{Tap: true}, Effect: &gameast.AddMana{Pool: []gameast.ManaSymbol{{Raw: "{g}", Color: []string{"G"}}}}}}}})
	out := NewYggdrasilHatWithNoise(nil, 50, 0).AssignBlockers(gs, 0, []*gameengine.Permanent{wurm})
	if len(out[wurm]) != 0 {
		t.Fatal("at 40 life the mana creature is worth more than 6 life; no chump")
	}
}

func TestBlockChoice_ChumpWithTheTokenNotThePayoff(t *testing.T) {
	gs, wurm := blockGame(t, 4)
	payoff := addBlocker(gs, &gameengine.Card{Name: "Zulaport Cutthroat", Owner: 0, Types: []string{"creature"}, BasePower: 1, BaseToughness: 1,
		AST: &gameast.CardAST{Name: "Zulaport Cutthroat", Abilities: []gameast.Ability{&gameast.Triggered{Raw: "whenever this creature or another creature you control dies, each opponent loses 1 life and you gain 1 life"}}}})
	token := addBlocker(gs, &gameengine.Card{Name: "Saproling", Owner: 0, Types: []string{"creature", "token"}, BasePower: 1, BaseToughness: 1})
	out := NewYggdrasilHatWithNoise(nil, 50, 0).AssignBlockers(gs, 0, []*gameengine.Permanent{wurm})
	if len(out[wurm]) != 1 || out[wurm][0] != token {
		t.Fatalf("at 4 life the Saproling chumps, not %v", out[wurm])
	}
	_ = payoff
}
