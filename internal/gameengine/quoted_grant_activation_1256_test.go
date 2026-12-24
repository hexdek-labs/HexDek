package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// #1256 — 'Equipped creature has "{T}, Sacrifice Blazing Torch: ..."' and
// 'All Slivers have "{2}, Sacrifice this permanent: ..."' were exported as
// activated abilities of the granting card itself. Rows verbatim from the
// prod dataset (2026-12).
const blazingTorchRow = `{"name": "Blazing Torch", "oracle_text": "Equipped creature can't be blocked by Vampires or Zombies.\nEquipped creature has \"{T}, Sacrifice Blazing Torch: Blazing Torch deals 2 damage to any target.\"\nEquip {1} ({1}: Attach to target creature you control. Equip only as a sorcery.)", "type_line": "Artifact — Equipment", "mana_cost": "{1}", "cmc": 1.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Blazing Torch", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "equip_restriction", "args": ["be blocked by vampires or zombies", {"__ast_type__": "Filter", "base": "equipped_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "equipped creature can't be blocked by vampires or zombies"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["equipped creature has \"{t}"]}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 2, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "equipped creature has \"{t}, sacrifice ~: ~ deals 2 damage to any target.\""}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{1}"], "raw": "equip {1}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

const acidicSliverRow = `{"name": "Acidic Sliver", "oracle_text": "All Slivers have \"{2}, Sacrifice this permanent: This permanent deals 2 damage to any target.\"", "type_line": "Creature — Sliver", "mana_cost": "{B}{R}", "cmc": 2.0, "colors": ["B", "R"], "ast": {"__ast_type__": "CardAST", "name": "Acidic Sliver", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["all slivers have \"{2}"]}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 2, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "all slivers have \"{2}, sacrifice this permanent: this permanent deals 2 damage to any target.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func loadGrantRow(t *testing.T, row, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(row))
	if err != nil {
		t.Fatalf("load %s: %v", name, err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("%s not loaded", name)
	}
	return ast
}

func grantActivatedIdx(t *testing.T, ast *gameast.CardAST) int {
	t.Helper()
	for i, ab := range ast.Abilities {
		if _, ok := ab.(*gameast.Activated); ok {
			return i
		}
	}
	t.Fatalf("%s: no Activated node in the row", ast.Name)
	return -1
}

func TestQuotedGrant_UnattachedBlazingTorchCannotShoot(t *testing.T) {
	gs := newOnceGame(t)
	ast := loadGrantRow(t, blazingTorchRow, "Blazing Torch")
	torch := addPerm(gs, 0, "Blazing Torch", []string{"artifact", "equipment"})
	torch.Card.AST = ast
	idx := grantActivatedIdx(t, ast)
	before := gs.Seats[1].Life

	if ActivationLimitAllows(gs, torch, idx) {
		t.Errorf("enumerator gate offers the Torch's own grant clause as an ability")
	}
	err := ActivateAbility(gs, 0, torch, idx, nil)
	DrainStack(gs)
	if err == nil {
		t.Errorf("unattached Blazing Torch activated its granted ability itself")
	}
	if gs.Seats[1].Life != before {
		t.Errorf("opponent life %d -> %d: the Torch dealt damage", before, gs.Seats[1].Life)
	}
	found := false
	for _, p := range gs.Seats[0].Battlefield {
		if p == torch {
			found = true
		}
	}
	if !found {
		t.Errorf("Blazing Torch was sacrificed")
	}
}

func TestQuotedGrant_SliverLordGrantIsNotItsOwnFreeAbility(t *testing.T) {
	gs := newOnceGame(t)
	ast := loadGrantRow(t, acidicSliverRow, "Acidic Sliver")
	sliver := addCreature(gs, 0, "Acidic Sliver", 2, 2)
	sliver.Card.AST = ast
	sliver.SummoningSick = false
	idx := grantActivatedIdx(t, ast)
	before := gs.Seats[1].Life
	// No mana at all: the exported row has mana=null, so on main this was free.
	err := ActivateAbility(gs, 0, sliver, idx, nil)
	DrainStack(gs)
	if err == nil {
		t.Errorf("Acidic Sliver activated its grant clause with no mana paid")
	}
	if gs.Seats[1].Life != before {
		t.Errorf("opponent life %d -> %d", before, gs.Seats[1].Life)
	}
}

// Grant heads of every exported shape are refused; plain cost pieces are
// not. A quote in the EFFECT ("{2}: target creature gains "{T}: ..."") is
// not in Cost.Extra and is unaffected.
func TestQuotedGrant_CostHeadShapes(t *testing.T) {
	for _, s := range []string{"{2}", "sacrifice a creature", "threshold - {1}{u}", "remove a +1/+1 counter from this creature"} {
		if costIsQuotedGrantHead(s) {
			t.Errorf("plain cost %q flagged as a grant head", s)
		}
	}
	for _, s := range []string{`equipped creature has "{t}`, `all slivers have "{2}`, `creatures you control gain "{t}`,
		`it has "sacrifice this token`, `enchanted creature has vigilance and "{w}`,
		`• create a 1/1 colorless eldrazi scion creature token with "sacrifice this token`} {
		if !costIsQuotedGrantHead(s) {
			t.Errorf("grant head %q not recognised", s)
		}
	}
}
