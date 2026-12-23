package gameengine

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// #1188 — "Activate only once each turn" (CR 602.5b), per object.

// Mindful Biomancer shape: "{2}{G}: This creature gets +2/+2 until end of
// turn. Activate only once each turn." Three parser shapes for the sentence.
func biomancerAST(shape string) *gameast.CardAST {
	act := &gameast.Activated{
		Cost: gameast.Cost{Mana: &gameast.ManaCost{Symbols: []gameast.ManaSymbol{
			{Raw: "{2}", Generic: 2}, {Raw: "{g}", Color: []string{"G"}},
		}}},
		Effect: &gameast.Buff{Power: 2, Toughness: 2, Target: gameast.Filter{Base: "self"}, Duration: "until_end_of_turn"},
		Raw:    "{2}{g}: this creature gets +2/+2 until end of turn",
	}
	abs := []gameast.Ability{act}
	switch shape {
	case "timing":
		act.TimingRestriction = "once_per_turn"
	case "raw":
		act.Raw += ". activate only once each turn"
	case "static":
		abs = append(abs, &gameast.Static{Raw: "activate only once each turn"})
	}
	return &gameast.CardAST{Name: "Mindful Biomancer", Abilities: abs}
}

func newOnceGame(t *testing.T) *GameState {
	t.Helper()
	gs := NewGameState(4, rand.New(rand.NewSource(1188)), nil)
	gs.Turn, gs.Active = 1, 0
	gs.Phase, gs.Step = "precombat_main", ""
	return gs
}

func activateWithMana(gs *GameState, seat int, p *Permanent) error {
	gs.Seats[seat].ManaPool = 3
	EnsureTypedPool(gs.Seats[seat])
	gs.Seats[seat].Mana.G = 3
	err := ActivateAbility(gs, seat, p, 0, nil)
	DrainStack(gs)
	return err
}

func TestOnceEachTurn_AllParserShapes(t *testing.T) {
	for _, shape := range []string{"timing", "raw", "static"} {
		t.Run(shape, func(t *testing.T) {
			gs := newOnceGame(t)
			p := addCreature(gs, 0, "Mindful Biomancer", 2, 2)
			p.Card.AST = biomancerAST(shape)

			if err := activateWithMana(gs, 0, p); err != nil {
				t.Fatalf("first activation refused: %v", err)
			}
			if err := activateWithMana(gs, 0, p); err == nil {
				t.Fatalf("second activation in the same turn was allowed")
			}
			if p.Power() != 4 {
				t.Fatalf("power = %d after one allowed pump, want 4", p.Power())
			}
			gs.Turn = 2 // next game turn
			if err := activateWithMana(gs, 0, p); err != nil {
				t.Fatalf("activation on the next turn refused: %v", err)
			}
		})
	}
}

// No restriction text: unlimited, as before.
func TestOnceEachTurn_UnrestrictedAbilityUnchanged(t *testing.T) {
	gs := newOnceGame(t)
	p := addCreature(gs, 0, "Shade", 2, 2)
	p.Card.AST = biomancerAST("none")
	for i := 0; i < 3; i++ {
		if err := activateWithMana(gs, 0, p); err != nil {
			t.Fatalf("unrestricted activation %d refused: %v", i+1, err)
		}
	}
}

// CR 602.5b: the limit stays with the object across a control change; a new
// object (left and re-entered the battlefield, CR 400.7) has a fresh limit.
func TestOnceEachTurn_ControlChangeKeepsFlickerResets(t *testing.T) {
	gs := newOnceGame(t)
	p := addCreature(gs, 0, "Mindful Biomancer", 2, 2)
	p.Card.AST = biomancerAST("timing")
	if err := activateWithMana(gs, 0, p); err != nil {
		t.Fatalf("first activation refused: %v", err)
	}
	// Seat 1 steals it this turn.
	gs.Seats[0].Battlefield = gs.Seats[0].Battlefield[:0]
	p.Controller = 1
	gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, p)
	if err := activateWithMana(gs, 1, p); err == nil {
		t.Fatalf("new controller activated it again in the same turn (CR 602.5b)")
	}
	// A new object with the same card.
	fresh := addCreature(gs, 1, "Mindful Biomancer", 2, 2)
	fresh.Card.AST = biomancerAST("timing")
	if err := activateWithMana(gs, 1, fresh); err != nil {
		t.Fatalf("a different object was refused: %v", err)
	}
}

// Akki Avalanchers as the parser actually emits it (CI AST sample): the
// restriction is a separate Static node. Sacrifice-a-land cost.
func TestOnceEachTurn_AkkiAvalanchersRealAST(t *testing.T) {
	corp, err := astload.Load("../../data/judge/ci-ast-sample.jsonl")
	if err != nil {
		t.Skipf("CI AST sample unavailable: %v", err)
	}
	ast, ok := corp.Get("Akki Avalanchers")
	if !ok {
		t.Skip("Akki Avalanchers not in the CI AST sample")
	}
	gs := newOnceGame(t)
	p := addCreature(gs, 0, "Akki Avalanchers", 2, 1)
	p.Card.AST = ast
	for i := 0; i < 3; i++ {
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, &Permanent{
			Card: &Card{Name: "Mountain", Owner: 0, Types: []string{"land"}}, Controller: 0,
			Flags: map[string]int{}, Counters: map[string]int{}, Timestamp: gs.NextTimestamp(),
		})
	}
	idx := -1
	for i, a := range ast.Abilities {
		if _, ok := a.(*gameast.Activated); ok {
			idx = i
			break
		}
	}
	if err := ActivateAbility(gs, 0, p, idx, nil); err != nil {
		t.Fatalf("first activation refused: %v", err)
	}
	DrainStack(gs)
	if err := ActivateAbility(gs, 0, p, idx, nil); err == nil {
		t.Fatalf("second activation in the same turn was allowed")
	}
	lands := 0
	for _, q := range gs.Seats[0].Battlefield {
		if q.Card != nil && q.Card.Name == "Mountain" {
			lands++
		}
	}
	if lands != 2 {
		t.Fatalf("lands left = %d, want 2 (one sacrificed; refused activation must not pay)", lands)
	}
}
