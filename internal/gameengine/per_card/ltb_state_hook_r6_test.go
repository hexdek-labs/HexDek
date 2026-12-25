package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r6 g501: Gelatinous Cube and Mechanized Warfare have no
// leaves-the-battlefield trigger, but their per_card permanent_ltb
// bookkeeping handlers went on the stack every time ANY permanent left the
// battlefield and resolved doing nothing. Rows as exported by
// scripts/export_ast_dataset.py.
const ltbStateHookRows = `{"name": "Gelatinous Cube", "oracle_text": "Engulf \u2014 When this creature enters, exile target non-Ooze creature an opponent controls until this creature leaves the battlefield.\nDissolve \u2014 {X}{B}: Put target creature card with mana value X exiled with this creature into its owner's graveyard.", "type_line": "Creature \u2014 Ooze", "ast": {"__ast_type__": "CardAST", "name": "Gelatinous Cube", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["engulf - when this creature enters, exile target non-ooze creature an opponent controls until this creature leaves the battlefield"], "layer": null}, "raw": "engulf - when this creature enters, exile target non-ooze creature an opponent controls until this creature leaves the battlefield"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["dissolve - {x}{b}"]}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["put target creature card with mana value x exiled with this creature into its owner's graveyard"], "layer": null}, "timing_restriction": null, "raw": "dissolve - {x}{b}: put target creature card with mana value x exiled with this creature into its owner's graveyard"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mechanized Warfare", "oracle_text": "If a red or artifact source you control would deal damage to an opponent or a permanent an opponent controls, it deals that much damage plus 1 instead.", "type_line": "Enchantment", "ast": {"__ast_type__": "CardAST", "name": "Mechanized Warfare", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["a red or artifact source you control would deal damage to an opponent or a permanent an opponent controls", "it deals that much damage plus 1 instead"], "layer": null}, "raw": "if a red or artifact source you control would deal damage to an opponent or a permanent an opponent controls, it deals that much damage plus 1 instead"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func ltbRowAST(t *testing.T, name string) *astload.Corpus {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(ltbStateHookRows))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := c.Get(name); !ok {
		t.Fatalf("no row for %s", name)
	}
	return c
}

func stackPushesBy(gs *gameengine.GameState, name string) int {
	n := 0
	for _, e := range gs.EventLog {
		if e.Kind == "stack_push" && e.Source == name {
			n++
		}
	}
	return n
}

func TestLTBStateHook_UnrelatedPermanentLeavingPutsNothingOnTheStack(t *testing.T) {
	for _, name := range []string{"Gelatinous Cube", "Mechanized Warfare"} {
		gs := newGame(t, 2)
		gs.EventPolicy = gameengine.EventLogFull
		gs.Turn, gs.Active = 3, 0
		c := ltbRowAST(t, name)
		ast, _ := c.Get(name)
		p := addPerm(gs, 0, name, "creature")
		p.Card.BasePower, p.Card.BaseToughness = 2, 2
		p.Card.AST = ast
		other := addPerm(gs, 1, "Bystander", "creature")
		other.Card.BasePower, other.Card.BaseToughness = 1, 1
		gameengine.DestroyPermanent(gs, other, nil)
		gameengine.DrainStack(gs)
		if n := stackPushesBy(gs, name); n != 0 {
			t.Fatalf("%s: %d abilities put on the stack when an unrelated permanent left", name, n)
		}
	}
}

func TestLTBStateHook_GelatinousCubeLeavingReturnsTheEngulfedCreature(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	c := ltbRowAST(t, "Gelatinous Cube")
	ast, _ := c.Get("Gelatinous Cube")
	cube := addPerm(gs, 0, "Gelatinous Cube", "creature", "ooze")
	cube.Card.BasePower, cube.Card.BaseToughness = 4, 3
	cube.Card.AST = ast
	victim := addPerm(gs, 1, "Victim", "creature")
	victim.Card.BasePower, victim.Card.BaseToughness = 3, 3
	gelatinousCubeEngulf(gs, cube)
	if len(cube.LinkedExile) != 1 {
		t.Fatalf("engulf exiled %d cards, want 1", len(cube.LinkedExile))
	}
	gameengine.DestroyPermanent(gs, cube, nil)
	gameengine.DrainStack(gs)
	back := false
	for _, p := range gs.Seats[1].Battlefield {
		back = back || (p != nil && p.Card == victim.Card)
	}
	if !back {
		t.Fatal("the engulfed creature did not return when Gelatinous Cube left")
	}
}
