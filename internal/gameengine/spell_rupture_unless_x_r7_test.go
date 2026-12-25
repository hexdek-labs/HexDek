package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r7 g603/g604: Spell Rupture ("Counter target spell unless its
// controller pays {X}, where X is the greatest power among creatures you
// control") countered spells while its caster controlled no creatures
// (X = 0). The exporter renders it as a CounterSpell with no unless cost.
// AST shape from scripts/export_ast_dataset.py.

func spellRuptureSetup(t *testing.T) (*GameState, *StackItem) {
	t.Helper()
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active, gs.Phase = 3, 1, "main"
	victim := &StackItem{ID: 800, Kind: "spell", Controller: 1,
		Card: &Card{Name: "Graf Harvest", Owner: 1, Types: []string{"enchantment"}}}
	gs.Stack = append(gs.Stack, victim)
	body := &gameast.CounterSpell{Target: gameast.Filter{Base: "spell", Quantifier: "one", YouControl: true}}
	card := &Card{Name: "Spell Rupture", Owner: 0, Types: []string{"instant"}, AST: &gameast.CardAST{
		Name: "Spell Rupture", Abilities: []gameast.Ability{&gameast.Static{
			Modification: &gameast.Modification{ModKind: "typed_spell_effect", Args: []interface{}{body}},
			Raw:          "counter target spell unless its controller pays {x}, where x is the greatest power among creatures you control",
		}},
	}}
	gs.Stack = append(gs.Stack, &StackItem{ID: 801, Kind: "spell", Controller: 0, Card: card, Effect: body})
	return gs, victim
}

func TestSpellRupture_XZeroDoesNotCounter(t *testing.T) {
	gs, victim := spellRuptureSetup(t)
	ResolveStackTop(gs)
	if victim.Countered {
		t.Fatal("Spell Rupture countered a spell with X = 0 (its caster controls no creatures)")
	}
}

func TestSpellRupture_CountersWhenXUnpaid(t *testing.T) {
	gs, victim := spellRuptureSetup(t)
	addBattlefield(gs, 0, "Big", 3, 3, "creature")
	gs.Seats[1].ManaPool = 2
	ResolveStackTop(gs)
	if !victim.Countered {
		t.Fatal("X = 3 with only 2 mana available: the spell should be countered")
	}
}

func TestSpellRupture_PaidXSavesTheSpell(t *testing.T) {
	gs, victim := spellRuptureSetup(t)
	addBattlefield(gs, 0, "Big", 3, 3, "creature")
	gs.Seats[1].ManaPool = 3
	ResolveStackTop(gs)
	if victim.Countered {
		t.Fatal("its controller could pay X = 3: the spell should not be countered")
	}
	if gs.Seats[1].ManaPool != 0 {
		t.Fatalf("pool after paying X = 3 is %d, want 0", gs.Seats[1].ManaPool)
	}
}
