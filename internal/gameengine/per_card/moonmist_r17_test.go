package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Verbatim prod rows.
const moonmistR17Rows = `{"name": "Moonmist", "oracle_text": "Transform all Humans. Prevent all combat damage that would be dealt this turn by creatures other than Werewolves and Wolves. (Only double-faced cards can be transformed.)", "type_line": "Instant", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Moonmist", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["moonmist"], "layer": null}, "raw": "<long-tail:moonmist>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Wolfbitten Captive // Krallenhorde Killer", "oracle_text": "{1}{G}: This creature gets +2/+2 until end of turn. Activate only once each turn.\nAt the beginning of each upkeep, if no spells were cast last turn, transform this creature.\n{3}{G}: This creature gets +4/+4 until end of turn. Activate only once each turn.\nAt the beginning of each upkeep, if a player cast two or more spells last turn, transform this creature.", "type_line": "Creature — Human Werewolf // Creature — Werewolf", "mana_cost": "", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Wolfbitten Captive // Krallenhorde Killer", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Buff", "kind": "buff", "power": 2, "toughness": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "timing_restriction": "once_per_turn", "raw": "{1}{g}: this creature gets +2/+2 until end of turn"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "no_spells_cast_last_turn", "args": []}, "body": {"__ast_type__": "Modification", "kind": "transform_self", "args": [], "layer": null}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each upkeep, if no spells were cast last turn, transform this creature"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{3}", "generic": 3, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Buff", "kind": "buff", "power": 4, "toughness": 4, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "timing_restriction": "once_per_turn", "raw": "{3}{g}: this creature gets +4/+4 until end of turn"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "two_plus_spells_cast_last_turn", "args": []}, "body": {"__ast_type__": "Modification", "kind": "transform_self", "args": [], "layer": null}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each upkeep, if a player cast two or more spells last turn, transform this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

// Moonmist ("Transform all Humans. Prevent all combat damage that would be
// dealt this turn by creatures other than Werewolves and Wolves.") is a
// <long-tail> placeholder with no handler. Tape r15 g1405 #1567: Human
// Werewolf DFCs didn't transform. Tape r17 g1603 #341-#344: an attacking
// Satyr token dealt 2 combat damage that should have been prevented.
func TestMoonmistR17_TransformsHumansAndPreventsNonWolfCombatDamage(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(moonmistR17Rows))
	if err != nil {
		t.Fatal(err)
	}
	mmAST, _ := corpus.Get("Moonmist")
	capAST, _ := corpus.Get("Wolfbitten Captive // Krallenhorde Killer")
	gs := newGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 17, 2, "beginning", "draw"
	captive := addPerm(gs, 2, "Wolfbitten Captive", "creature", "human", "werewolf")
	captive.Card.AST = capAST
	captive.Card.TypeLine = "Creature — Human Werewolf"
	captive.Card.BasePower, captive.Card.BaseToughness = 1, 1
	gameengine.InitDFCFaces(captive, capAST, &gameast.CardAST{Name: "Krallenhorde Killer"}, "Wolfbitten Captive", "Krallenhorde Killer")
	satyr := addPerm(gs, 2, "Satyr Token", "token", "creature", "satyr")
	satyr.Card.TypeLine = "Token Creature — Satyr"
	satyr.Card.BasePower, satyr.Card.BaseToughness = 2, 2
	wolf := addPerm(gs, 2, "Young Wolf", "creature", "wolf")
	wolf.Card.TypeLine = "Creature — Wolf"
	wolf.Card.BasePower, wolf.Card.BaseToughness = 1, 1

	mm := &gameengine.Card{Name: "Moonmist", Owner: 2, Types: []string{"instant"}, TypeLine: "instant", AST: mmAST, CMC: 2, ManaCostString: "{1}{G}"}
	gs.Seats[2].Hand = append(gs.Seats[2].Hand, mm)
	gameengine.AddMana(gs, gs.Seats[2], "G", 2, "probe")
	if err := gameengine.CastSpell(gs, 2, mm, nil); err != nil {
		t.Fatal(err)
	}
	gameengine.DrainStack(gs)
	if !captive.Transformed {
		t.Fatal("Moonmist did not transform the Human Werewolf")
	}

	gs.Phase, gs.Step = "combat", "combat_damage"
	gameengine.SetAttackerDefender(satyr, 3)
	gameengine.SetAttackerDefender(wolf, 3)
	life := gs.Seats[3].Life
	gameengine.DealCombatDamageStep(gs, []*gameengine.Permanent{satyr, wolf}, map[*gameengine.Permanent][]*gameengine.Permanent{}, false)
	if got := life - gs.Seats[3].Life; got != 1 {
		t.Fatalf("S3 lost %d life to combat, want 1 (only the Wolf's damage; the Satyr's is prevented)", got)
	}
}
