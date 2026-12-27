package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Verbatim prod row.
const destinedThiefRow = `{"name": "The Destined Thief", "oracle_text": "The Destined Thief can't be blocked.\n{U}, {T}: Another target creature you control can't be blocked this turn.\nWhenever one or more creatures you control deal combat damage to one or more players, draw a card, then discard a card. If you have a full party, instead draw three cards.", "type_line": "Legendary Creature — Human Rogue", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "The Destined Thief", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["~ can't be blocked"], "layer": null}, "raw": "~ can't be blocked"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "unblockable", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "timing_restriction": null, "raw": "{u}, {t}: another target creature you control can't be blocked this turn"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "one_or_more_creatures_combat_damage", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["to one or more players, draw a card, then discard a card"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever one or more creatures you control deal combat damage to one or more players, draw a card, then discard a card"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "state_flag_check", "args": ["full_party"], "layer": null}, "instead draw three cards"], "layer": null}, "raw": "if you have a full party, instead draw three cards"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

// Tape r17 g1601 #1099, #1106, #1523, #1846: The Destined Thief's
// "Whenever one or more creatures you control deal combat damage to one
// or more players, draw a card, then discard a card" resolved as
// untyped_effect {raw=to one or more players, draw a card, then discard
// a card} and nobody drew or discarded.
func TestDestinedThiefR17_CombatDamageTriggerLoots(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(destinedThiefRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("The Destined Thief")
	var trig *gameast.Triggered
	for _, ab := range ast.Abilities {
		if tr, ok := ab.(*gameast.Triggered); ok {
			trig = tr
		}
	}
	if trig == nil {
		t.Fatal("no triggered ability on the prod row")
	}
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 30, 0, "combat", "combat_damage"
	thief := addBattlefieldWithAST(gs, 0, "The Destined Thief", 2, 2, ast, "legendary", "creature", "human", "rogue")
	addLibrary(gs, 0, "Draw A", "Draw B")
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, &Card{Name: "Held Card", Owner: 0, Types: []string{"land"}})
	ResolveEffect(gs, thief, trig.Effect)
	if got := len(gs.Seats[0].Library); got != 1 {
		t.Fatalf("library %d after the trigger, want 1 (draw a card)", got)
	}
	if got := len(gs.Seats[0].Hand); got != 1 {
		t.Fatalf("hand %d after the trigger, want 1 (draw a card, then discard a card)", got)
	}
	if got := len(gs.Seats[0].Graveyard); got != 1 {
		t.Fatalf("graveyard %d after the trigger, want 1 (the discarded card)", got)
	}
}
