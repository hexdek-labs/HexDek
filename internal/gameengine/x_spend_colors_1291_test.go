package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// #1291 — "Spend only black mana on X." was not enforced: X was paid with
// any mana. Rows are verbatim prod ast_dataset.jsonl entries (2026-12-23
// export).
const xColorRows = `
{"name": "Crypt Rats", "oracle_text": "{X}: This creature deals X damage to each creature and each player. Spend only black mana on X.", "type_line": "Creature — Rat", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Crypt Rats", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{x}", "generic": 0, "color": [], "is_x": true, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": "x", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "{x}: this creature deals x damage to each creature and each player"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "spend_only_color_on_x", "args": ["black"], "layer": null}, "raw": "spend only black mana on x"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Drain Life", "oracle_text": "Spend only black mana on X.\nDrain Life deals X damage to any target. You gain life equal to the damage dealt, but not more life than the player's life total before the damage was dealt, the planeswalker's loyalty before the damage was dealt, or the creature's toughness.", "type_line": "Sorcery", "mana_cost": "{X}{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Drain Life", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "spend_only_color_on_x", "args": ["black"], "layer": null}, "raw": "spend only black mana on x"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": "x", "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "layer": null}, "raw": "~ deals x damage to any target"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "GainLife", "kind": "gain_life", "amount": "var", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "you gain life equal to the damage dealt, but not more life than the player's life total before the damage was dealt, the planeswalker's loyalty before the damage was dealt, or the creature's toughness"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func xColorAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(xColorRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return ast
}

// Drain Life ({X}{1}{B}) with {B}{B}{R}{R}{R}: the base cost takes one
// black, so X can be at most 1 (the other black), not 3.
func TestXColor_DrainLifeXOnlyFromBlack(t *testing.T) {
	gs := sbGame(t)
	card := &Card{Name: "Drain Life", Owner: 0, Types: []string{"sorcery"}, ManaCostString: "{X}{1}{B}", CMC: 2,
		AST: xColorAST(t, "Drain Life")}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	p := EnsureTypedPool(gs.Seats[0])
	*p = ColoredManaPool{B: 2, R: 3}
	gs.Seats[0].ManaPool = 5
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if got := 20 - gs.Seats[1].Life; got != 1 {
		t.Errorf("Drain Life dealt %d, want 1 (X paid only with black)", got)
	}
}

// Crypt Rats with {B}{R}{R}{R}: X is at most 1 (it deals X to each
// creature, itself included).
func TestXColor_CryptRatsXOnlyFromBlack(t *testing.T) {
	gs := sbGame(t)
	ast := xColorAST(t, "Crypt Rats")
	rats := addBattlefieldWithAST(gs, 0, "Crypt Rats", 1, 1, ast, "creature", "rat")
	rats.Card.BaseToughness = 5
	idx := -1
	for i, ab := range ast.Abilities {
		if _, ok := ab.(*gameast.Activated); ok {
			idx = i
		}
	}
	p := EnsureTypedPool(gs.Seats[0])
	*p = ColoredManaPool{B: 1, R: 3}
	gs.Seats[0].ManaPool = 4
	if err := ActivateAbility(gs, 0, rats, idx, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if rats.MarkedDamage != 1 {
		t.Errorf("Crypt Rats dealt itself %d, want 1 (X paid only with black)", rats.MarkedDamage)
	}
}
