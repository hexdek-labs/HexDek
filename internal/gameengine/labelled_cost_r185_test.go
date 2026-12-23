package gameengine

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// #1206 — "Domain — {5}{R}: ..." was free: the labelled cost sat in
// Cost.Extra and was never charged. Real AST row from the CI sample.
func TestLabelledActivatedCost_IsCharged(t *testing.T) {
	corp, err := astload.Load("../../data/judge/ci-ast-sample.jsonl")
	if err != nil {
		t.Skipf("CI AST sample unavailable: %v", err)
	}
	ast, ok := corp.Get("A-Radha's Firebrand")
	if !ok {
		t.Skip("A-Radha's Firebrand not in the CI AST sample")
	}
	idx := -1
	for i, a := range ast.Abilities {
		if _, ok := a.(*gameast.Activated); ok {
			idx = i
			break
		}
	}
	gs := NewGameState(2, rand.New(rand.NewSource(1206)), nil)
	gs.Turn, gs.Active = 1, 0
	gs.Phase, gs.Step = "precombat_main", ""
	p := addCreature(gs, 0, "A-Radha's Firebrand", 2, 2)
	p.Card.AST = ast
	seat := gs.Seats[0]
	EnsureTypedPool(seat)

	if err := ActivateAbility(gs, 0, p, idx, nil); err == nil {
		t.Fatalf("Domain — {5}{R} ability activated with an empty mana pool")
	}
	seat.ManaPool = 6
	seat.Mana.R = 1
	seat.Mana.Any = 5
	if err := ActivateAbility(gs, 0, p, idx, nil); err != nil {
		t.Fatalf("activation with {5}{R} available refused: %v", err)
	}
	if left := seat.Mana.Total(); left != 0 {
		t.Fatalf("mana left after paying {5}{R} = %d, want 0", left)
	}
}
