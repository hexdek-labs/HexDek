package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// #1468: the generic group combat-damage dispatcher didn't read a comma
// list of subtypes ("one or more Mutants, Ninjas, and/or Turtles you
// control" — Heroes in a Half Shell; Vaan, Street Thief) or "that
// entered this turn" (Goro-Goro and Satoru), so those triggers were left
// to the bearer's own combat-damage dispatch. Rows are verbatim prod
// ast_dataset.jsonl entries.
const groupCDCommaRows = `
{"name": "Heroes in a Half Shell", "oracle_text": "Vigilance, menace, trample, haste\nWhenever one or more Mutants, Ninjas, and/or Turtles you control deal combat damage to a player, put a +1/+1 counter on each of those creatures and draw a card.", "type_line": "Legendary Creature — Mutant Ninja Turtle", "mana_cost": "{W}{U}{B}{R}{G}", "cmc": 5.0, "colors": ["B", "G", "R", "U", "W"], "ast": {"__ast_type__": "CardAST", "name": "Heroes in a Half Shell", "abilities": [{"__ast_type__": "Keyword", "name": "vigilance", "args": [], "raw": "vigilance"}, {"__ast_type__": "Keyword", "name": "menace", "args": [], "raw": "menace"}, {"__ast_type__": "Keyword", "name": "trample", "args": [], "raw": "trample"}, {"__ast_type__": "Keyword", "name": "haste", "args": [], "raw": "haste"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "compound_tribe_combat_damage", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "of", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever one or more mutants, ninjas, and/or turtles you control deal combat damage to a player, put a +1/+1 counter on each of those creatures and draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Goro-Goro and Satoru", "oracle_text": "Whenever one or more creatures you control that entered this turn deal combat damage to a player, create a 5/5 red Dragon Spirit creature token with flying.\n{1}{R}: Creatures you control gain haste until end of turn.", "type_line": "Legendary Creature — Goblin Human", "mana_cost": "{U}{B}{R}", "cmc": 3.0, "colors": ["B", "R", "U"], "ast": {"__ast_type__": "CardAST", "name": "Goro-Goro and Satoru", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "group_combat_damage_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [5, 5], "types": ["dragon", "spirit"], "color": ["R"], "keywords": ["flying"], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever one or more creatures you control that entered this turn deal combat damage to a player, create a 5/5 red dragon spirit creature token with flying"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "haste", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "timing_restriction": null, "raw": "{1}{r}: creatures you control gain haste until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func groupCDCommaAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(groupCDCommaRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return ast
}

func TestGroupCombatDamage_CommaSubtypeList(t *testing.T) {
	gs := groupCDGame(t, 2)
	for i := 0; i < 5; i++ {
		gs.Seats[0].Library = append(gs.Seats[0].Library, &Card{Name: "Library Card", Owner: 0})
	}
	addBattlefieldWithAST(gs, 0, "Heroes in a Half Shell", 4, 4, groupCDCommaAST(t, "Heroes in a Half Shell"), "creature", "mutant", "ninja", "turtle", "legendary")
	turtle := addBattlefield(gs, 0, "Turtle", 2, 2, "creature", "turtle")
	ninja := addBattlefield(gs, 0, "Ninja", 2, 2, "creature", "ninja")
	hand := len(gs.Seats[0].Hand)
	groupCDAttack(1, turtle, ninja)
	DealCombatDamageStep(gs, []*Permanent{turtle, ninja}, map[*Permanent][]*Permanent{}, false)
	DrainStack(gs)
	if got := len(gs.Seats[0].Hand) - hand; got != 1 {
		t.Fatalf("a Turtle and a Ninja connected with Heroes at home: drew %d, want 1", got)
	}
	bear := addBattlefield(gs, 0, "Bear", 2, 2, "creature", "bear")
	groupCDAttack(1, bear)
	DealCombatDamageStep(gs, []*Permanent{bear}, map[*Permanent][]*Permanent{}, false)
	DrainStack(gs)
	if got := len(gs.Seats[0].Hand) - hand; got != 1 {
		t.Fatalf("a Bear connecting triggered Heroes (drew %d in total)", got)
	}
}

func TestGroupCombatDamage_EnteredThisTurn(t *testing.T) {
	gs := groupCDGame(t, 2)
	addBattlefieldWithAST(gs, 0, "Goro-Goro and Satoru", 1, 1, groupCDCommaAST(t, "Goro-Goro and Satoru"), "creature", "goblin", "human", "legendary")
	old := addBattlefield(gs, 0, "Old Bear", 2, 2, "creature", "bear")
	groupCDAttack(1, old)
	DealCombatDamageStep(gs, []*Permanent{old}, map[*Permanent][]*Permanent{}, false)
	DrainStack(gs)
	if got := groupCDTokens(gs, 0, "dragon"); got != 0 {
		t.Fatalf("a creature that didn't enter this turn made %d Dragon Spirits", got)
	}
	fresh := addBattlefield(gs, 0, "Fresh Bear", 2, 2, "creature", "bear")
	fresh.EnteredThisTurn = true
	groupCDAttack(1, fresh)
	DealCombatDamageStep(gs, []*Permanent{fresh}, map[*Permanent][]*Permanent{}, false)
	DrainStack(gs)
	if got := groupCDTokens(gs, 0, "dragon"); got != 1 {
		t.Fatalf("a creature that entered this turn connected: %d Dragon Spirits, want 1", got)
	}
}
