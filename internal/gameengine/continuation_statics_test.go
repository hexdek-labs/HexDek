package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Continuation sentences: the parser files the second sentence of an
// ability as its own Static typed_spell_effect, which a permanent never
// resolved. Rows are verbatim prod ast_dataset.jsonl entries (2026-10-16).
const continuationRows = `
{"name": "Faerie Formation", "oracle_text": "Flying\n{3}{U}: Create a 1/1 blue Faerie creature token with flying. Draw a card.", "type_line": "Creature — Faerie", "mana_cost": "{4}{U}", "cmc": 5.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Faerie Formation", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{3}", "generic": 3, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [1, 1], "types": ["faerie"], "color": ["U"], "keywords": ["flying"], "is_copy_of": null, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "{3}{u}: create a 1/1 blue faerie creature token with flying"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Professional Face-Breaker", "oracle_text": "Menace\nWhenever one or more creatures you control deal combat damage to a player, create a Treasure token.\nSacrifice a Treasure: Exile the top card of your library. You may play that card this turn.", "type_line": "Creature — Human Warrior", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Professional Face-Breaker", "abilities": [{"__ast_type__": "Keyword", "name": "menace", "args": [], "raw": "menace"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "group_combat_damage_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": ["treasure", "artifact", "token"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever one or more creatures you control deal combat damage to a player, create a treasure token"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "treasure", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "library_top", "quantifier": "one", "count": 1, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, "timing_restriction": null, "raw": "sacrifice a treasure: exile the top card of your library"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "may_play_exiled", "args": ["this_turn"], "layer": null}], "layer": null}, "raw": "you may play that card this turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Crowd of True Believers", "oracle_text": "{T}: Target creature you control that's attacking alone gets +1/+0 until end of turn. You gain 1 life.", "type_line": "Creature — Human Citizen", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Crowd of True Believers", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Buff", "kind": "buff", "power": 1, "toughness": 0, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "timing_restriction": null, "raw": "{t}: target creature you control that's attacking alone gets +1/+0 until end of turn"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "GainLife", "kind": "gain_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "you gain 1 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func continuationPerm(t *testing.T, gs *GameState, name string, types ...string) *Permanent {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(continuationRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	for i := 0; i < 10; i++ {
		gs.Seats[0].Library = append(gs.Seats[0].Library, &Card{Name: "Filler", Owner: 0, Types: []string{"sorcery"}})
	}
	return addBattlefieldWithAST(gs, 0, name, 1, 1, ast, types...)
}

func TestContinuation_FaerieFormationDrawsAfterTheToken(t *testing.T) {
	gs := newFixtureGame(t)
	ff := continuationPerm(t, gs, "Faerie Formation", "creature", "shapeshifter")
	gs.Active = 0
	gs.Seats[0].ManaPool = 4
	if err := ActivateAbility(gs, 0, ff, 1, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if got := len(gs.Seats[0].Hand); got != 1 {
		t.Errorf("Faerie Formation should create a Faerie AND draw a card; hand = %d", got)
	}
}

func TestContinuation_CrowdOfTrueBelieversGainsLife(t *testing.T) {
	gs := newFixtureGame(t)
	crowd := continuationPerm(t, gs, "Crowd of True Believers", "creature", "human")
	gs.Active = 0
	life := gs.Seats[0].Life
	if err := ActivateAbility(gs, 0, crowd, 0, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if got := gs.Seats[0].Life - life; got != 1 {
		t.Errorf("Crowd of True Believers gained %d life, want 1", got)
	}
}

func TestContinuation_FaceBreakerGrantsPlayOfTheExiledCard(t *testing.T) {
	gs := newFixtureGame(t)
	fb := continuationPerm(t, gs, "Professional Face-Breaker", "creature", "human", "warrior")
	treasure := addBattlefield(gs, 0, "Treasure", 0, 0, "artifact", "treasure")
	_ = treasure
	gs.Active = 0
	if err := ActivateAbility(gs, 0, fb, 2, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	exile := gs.Seats[0].Exile
	if len(exile) != 1 {
		t.Fatalf("one card should be exiled from the top of the library, exile = %d", len(exile))
	}
	if g := gs.ZoneCastGrants[exile[0]]; g == nil || g.Duration != "until_end_of_turn" {
		t.Errorf("the exiled card should be playable this turn, grant = %+v", g)
	}
}
