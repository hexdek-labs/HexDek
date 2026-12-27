package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "You may have it deal 2 damage to target creature [that player
// controls]" (Skirk Commando, Spark Mage, Igneous Elemental + 5 more)
// decoded its target as any_target, so the damage hit a player instead of
// a creature. 4 seats; rows are verbatim prod ast_dataset.jsonl.

func anyTargetCreatureGame(t *testing.T, name string) (*GameState, *Permanent, *gameast.CardAST) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(anyTargetCreatureRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get(name)
	if ast == nil {
		t.Fatalf("no AST for %s", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(8)), nil)
	gs.Turn, gs.Active = 5, 0
	for i := 1; i < 4; i++ {
		gs.Seats[i].Life = 40
	}
	src := addBattlefieldWithAST(gs, 0, name, 2, 2, ast, "creature")
	return gs, src, ast
}

func anyTargetCreatureLifeLost(gs *GameState) int {
	n := 0
	for i := 1; i < 4; i++ {
		n += 40 - gs.Seats[i].Life
	}
	return n
}

func TestAnyTargetCreature_SkirkCommandoHitsTheDamagedPlayersCreature(t *testing.T) {
	gs, src, _ := anyTargetCreatureGame(t, "Skirk Commando")
	victim := addBattlefield(gs, 3, "Grizzly Bears", 2, 2, "creature")
	gs.Phase, gs.Step = "combat", "combat_damage"
	setPermFlag(src, flagAttacking, true)
	SetAttackerDefender(src, 3)
	DealCombatDamageStep(gs, []*Permanent{src}, map[*Permanent][]*Permanent{}, false)
	DrainStack(gs)
	if got := anyTargetCreatureLifeLost(gs); got != 2 {
		t.Errorf("opponents lost %d life, want only the 2 combat damage (the trigger hit a player)", got)
	}
	if permOnBattlefield(gs, victim) {
		t.Errorf("the damaged player's 2/2 survived Skirk Commando's 2 damage")
	}
}

func TestAnyTargetCreature_IgneousElementalETBHitsACreature(t *testing.T) {
	gs, src, ast := anyTargetCreatureGame(t, "Igneous Elemental")
	victim := addBattlefield(gs, 2, "Grizzly Bears", 2, 2, "creature")
	for _, ab := range ast.Abilities {
		if tr, ok := ab.(*gameast.Triggered); ok {
			PushTriggeredAbilityNode(gs, src, tr)
		}
	}
	DrainStack(gs)
	if got := anyTargetCreatureLifeLost(gs); got != 0 {
		t.Errorf("an opponent lost %d life; the 2 damage must go to a creature", got)
	}
	if permOnBattlefield(gs, victim) {
		t.Errorf("the opponent's 2/2 survived Igneous Elemental's 2 damage")
	}
}

const anyTargetCreatureRows = `
{"name": "Igneous Elemental", "oracle_text": "This spell costs {2} less to cast if there is a land card in your graveyard.\nWhen this creature enters, you may have it deal 2 damage to target creature.", "type_line": "Creature — Elemental", "mana_cost": "{4}{R}{R}", "cmc": 6.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Igneous Elemental", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "this_spell_colored_cost_reduce", "args": ["{2}", "if there is a land card in your graveyard"], "layer": null}, "raw": "this spell costs {2} less to cast if there is a land card in your graveyard"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Damage", "kind": "damage", "amount": 2, "target": {"__ast_type__": "Filter", "base": "any_target", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, you may have it deal 2 damage to target creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Skirk Commando", "oracle_text": "Whenever this creature deals combat damage to a player, you may have it deal 2 damage to target creature that player controls.\nMorph {2}{R} (You may cast this card face down as a 2/2 creature for {3}. Turn it face up any time for its morph cost.)", "type_line": "Creature — Goblin", "mana_cost": "{1}{R}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Skirk Commando", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "combat_damage_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Damage", "kind": "damage", "amount": 2, "target": {"__ast_type__": "Filter", "base": "any_target", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature deals combat damage to a player, you may have it deal 2 damage to target creature that player controls"}, {"__ast_type__": "Keyword", "name": "morph", "args": ["{2}{r}", {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}], "raw": "morph {2}{r}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "face_down_copy_effect", "args": ["vanilla"], "layer": "1"}, "raw": "(face-down characteristic override — variant=vanilla)"}], "parse_errors": [], "fully_parsed": true, "morph_cost": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "disguise_cost": null, "manifest_token": false, "has_morph": true, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Spark Mage", "oracle_text": "Whenever this creature deals combat damage to a player, you may have this creature deal 1 damage to target creature that player controls.", "type_line": "Creature — Dwarf Wizard", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Spark Mage", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "combat_damage_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "any_target", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature deals combat damage to a player, you may have this creature deal 1 damage to target creature that player controls"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
