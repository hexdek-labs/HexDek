package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r8 g702 #1516-#1519, g706 #1701-#1704: Chronicle of Victory and
// Etchings of the Chosen each put an empty triggered ability on the stack
// as they entered. "As this enters, choose a creature type" is a
// replacement effect, already applied as the permanent enters; the etb_as
// node was also pushed as an ETB trigger. Rows are the verbatim prod
// ast_dataset.jsonl entries.
const asEntersRows = `
{"name": "Etchings of the Chosen", "oracle_text": "As this enchantment enters, choose a creature type.\nCreatures you control of the chosen type get +1/+1.\n{1}, Sacrifice a creature of the chosen type: Target creature you control gains indestructible until end of turn. (Damage and effects that say \"destroy\" don't destroy it.)", "type_line": "Enchantment", "mana_cost": "{1}{W}{B}", "cmc": 3.0, "colors": ["B", "W"], "ast": {"__ast_type__": "CardAST", "name": "Etchings of the Chosen", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose_creature_type_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as this enchantment enters, choose a creature type"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem_chosen", "args": [1, 1], "layer": null}, "raw": "creatures you control of the chosen type get +1/+1"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "indestructible", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "timing_restriction": null, "raw": "{1}, sacrifice a creature of the chosen type: target creature you control gains indestructible until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Chronicle of Victory", "oracle_text": "As Chronicle of Victory enters, choose a creature type.\nCreatures you control of the chosen type get +2/+2 and have first strike and trample.\nWhenever you cast a spell of the chosen type, draw a card.", "type_line": "Legendary Artifact", "mana_cost": "{6}", "cmc": 6.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Chronicle of Victory", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose_creature_type_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as ~ enters, choose a creature type"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem_chosen", "args": [2, 2], "layer": null}, "raw": "creatures you control of the chosen type get +2/+2 and have first strike and trample"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_any", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "cast_trigger_tail", "args": ["a spell of the chosen type, draw a card"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast a spell of the chosen type, draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestAsEntersChoice_NoEmptyTriggerOnTheStack(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(asEntersRows)))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Chronicle of Victory", "Etchings of the Chosen"} {
		ast, _ := corpus.Get(name)
		gs := newTestGame(t, 2)
		gs.Turn, gs.Active = 3, 0
		gs.Phase, gs.Step = "main", "precombat_main"
		addBattlefield(gs, 0, "Goblin Guide", 2, 2, "creature", "goblin")
		p := addBattlefield(gs, 0, name, 0, 0, "enchantment")
		p.Card.AST = ast
		n0 := len(gs.EventLog)
		FirePermanentETBTriggers(gs, p)
		DrainStack(gs)
		for _, ev := range gs.EventLog[n0:] {
			if (ev.Kind == "stack_push" || ev.Kind == "triggered_ability") && ev.Source == name {
				t.Fatalf("%s put a triggered ability on the stack as it entered (%s)", name, ev.Kind)
			}
		}
		if p.ChosenCreatureType == "" {
			t.Fatalf("%s entered without a chosen creature type", name)
		}
	}
}
