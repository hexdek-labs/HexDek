package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r7 g606: Faramir, Steward of Gondor ("Whenever a legendary creature
// you control with mana value 4 or greater enters, you become the
// monarch") triggered on its own entry (mana value 3). The exporter keeps
// the actor as a legendary creature you control and drops the mana-value
// rider. AST shape from scripts/export_ast_dataset.py.

func faramirAST() *gameast.CardAST {
	return &gameast.CardAST{Name: "Faramir, Steward of Gondor", Abilities: []gameast.Ability{
		&gameast.Triggered{
			Trigger: gameast.Trigger{Event: "etb", Actor: &gameast.Filter{
				Base: "creature", Quantifier: "one", Count: gameast.NumInt(1),
				YouControl: true, Extra: []string{"legendary"},
			}},
			Effect: &gameast.ModificationEffect{ModKind: "become_monarch_typed"},
			Raw:    "whenever a legendary creature you control with mana value 4 or greater enters, you become the monarch",
		},
	}}
}

func enterWithCMC(gs *GameState, seat int, name string, cmc int, ast *gameast.CardAST, types ...string) *Permanent {
	p := addBattlefield(gs, seat, name, 2, 2, types...)
	p.Card.CMC = cmc
	p.Card.ManaCostString = "{X}"
	p.Card.AST = ast
	FirePermanentETBTriggers(gs, p)
	for len(gs.Stack) > 0 {
		ResolveStackTop(gs)
	}
	return p
}

func TestFaramir_NotOnItsOwnEntry(t *testing.T) {
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active, gs.Phase = 3, 0, "main"
	enterWithCMC(gs, 0, "Faramir, Steward of Gondor", 3, faramirAST(), "legendary", "creature")
	if IsMonarch(gs, 0) {
		t.Fatal("Faramir (mana value 3) made its controller the monarch off its own entry")
	}
}

func TestFaramir_ManaValueRider(t *testing.T) {
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active, gs.Phase = 3, 0, "main"
	far := addBattlefield(gs, 0, "Faramir, Steward of Gondor", 2, 3, "legendary", "creature")
	far.Card.AST = faramirAST()
	enterWithCMC(gs, 0, "Small Legend", 2, nil, "legendary", "creature")
	if IsMonarch(gs, 0) {
		t.Fatal("a mana value 2 legend made its controller the monarch")
	}
	enterWithCMC(gs, 0, "Big Legend", 5, nil, "legendary", "creature")
	if !IsMonarch(gs, 0) {
		t.Fatal("a mana value 5 legend should make its controller the monarch")
	}
}
