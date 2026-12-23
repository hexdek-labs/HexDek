package tournament

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// #1188 — the AI enumerator must not offer an "Activate only once each
// turn" ability after it was used this turn (ActivateAbility would refuse it
// and break the activation loop), and must offer it again next turn.
func TestBuildActivationOptions_OnceEachTurn(t *testing.T) {
	gs := gameengine.NewGameState(2, rand.New(rand.NewSource(1188)), nil)
	gs.Turn, gs.Active = 1, 0
	gs.Phase, gs.Step = "precombat_main", ""
	gs.Seats[0].Hat = &hat.GreedyHat{}
	card := &gameengine.Card{Name: "Mindful Biomancer", Owner: 0, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2,
		AST: &gameast.CardAST{Name: "Mindful Biomancer", Abilities: []gameast.Ability{&gameast.Activated{
			Cost:              gameast.Cost{Mana: &gameast.ManaCost{Symbols: []gameast.ManaSymbol{{Raw: "{1}", Generic: 1}}}},
			Effect:            &gameast.Buff{Power: 2, Toughness: 2, Target: gameast.Filter{Base: "self"}, Duration: "until_end_of_turn"},
			TimingRestriction: "once_per_turn",
			Raw:               "{1}: this creature gets +2/+2 until end of turn",
		}}}}
	p := &gameengine.Permanent{Card: card, Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(),
		Flags: map[string]int{}, Counters: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, p)
	fill := func() {
		gs.Seats[0].ManaPool = 5
		gameengine.EnsureTypedPool(gs.Seats[0])
		gs.Seats[0].Mana.Any = 5
	}

	fill()
	if n := len(buildActivationOptions(gs, 0, "main")); n != 1 {
		t.Fatalf("options before use = %d, want 1", n)
	}
	if err := gameengine.ActivateAbility(gs, 0, p, 0, nil); err != nil {
		t.Fatalf("activation refused: %v", err)
	}
	gameengine.DrainStack(gs)
	fill()
	if n := len(buildActivationOptions(gs, 0, "main")); n != 0 {
		t.Fatalf("options after use this turn = %d, want 0", n)
	}
	gs.Turn = 2
	if n := len(buildActivationOptions(gs, 0, "main")); n != 1 {
		t.Fatalf("options next turn = %d, want 1", n)
	}
}
