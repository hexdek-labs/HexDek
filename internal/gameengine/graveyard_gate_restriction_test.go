package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "Can't attack [or block] unless there are N or more [permanent] cards in
// your graveyard" is checked live (#1399: The Ancient One attacked with
// three permanent cards in the graveyard). Rows are verbatim prod
// ast_dataset.jsonl entries (2026-10-16 export).
const graveyardGateRows = `
{"name": "The Ancient One", "oracle_text": "Descend 8 — The Ancient One can't attack or block unless there are eight or more permanent cards in your graveyard.\n{2}{U}{B}: Draw a card, then discard a card. When you discard a card this way, target player mills cards equal to its mana value.", "type_line": "Legendary Creature — Spirit God", "mana_cost": "{U}{B}", "cmc": 2.0, "colors": ["B", "U"], "ast": {"__ast_type__": "CardAST", "name": "The Ancient One", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["descend 8 - ~ can't attack or block unless there are eight or more permanent cards in your graveyard"], "layer": null}, "raw": "descend 8 - ~ can't attack or block unless there are eight or more permanent cards in your graveyard"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Discard", "kind": "discard", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "chosen_by": "controller"}]}, "timing_restriction": null, "raw": "{2}{u}{b}: draw a card, then discard a card"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "you_action", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["a card this way, target player mills cards equal to its mana value"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when you discard a card this way, target player mills cards equal to its mana value"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "River Serpent", "oracle_text": "This creature can't attack unless there are five or more cards in your graveyard.\nCycling {U} ({U}, Discard this card: Draw a card.)", "type_line": "Creature — Serpent", "mana_cost": "{5}{U}", "cmc": 6.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "River Serpent", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["conditional_attack", "this creature can't attack unless"], "layer": null}, "raw": "this creature can't attack unless there are five or more cards in your graveyard"}, {"__ast_type__": "Keyword", "name": "cycling", "args": ["{u}"], "raw": "cycling {u}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func graveyardGateAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(graveyardGateRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return ast
}

func gateFillGraveyard(gs *GameState, seat, n int, types ...string) {
	for i := 0; i < n; i++ {
		gs.Seats[seat].Graveyard = append(gs.Seats[seat].Graveyard, &Card{Name: "GY", Owner: seat, Types: types})
	}
}

func TestGraveyardGate_TheAncientOneDescend8(t *testing.T) {
	gs := newFixtureGame(t)
	gs.Turn = 3
	ao := addBattlefieldWithAST(gs, 0, "The Ancient One", 8, 8, graveyardGateAST(t, "The Ancient One"), "legendary", "creature", "spirit", "god")
	atk := addBattlefield(gs, 1, "Grizzly Bears", 2, 2, "creature")
	gateFillGraveyard(gs, 0, 3, "creature")
	gateFillGraveyard(gs, 0, 6, "instant")
	if canAttackGS(gs, ao) || canBlockGS(gs, atk, ao) {
		t.Fatal("3 permanent cards (and 6 instants) in the graveyard: The Ancient One must not attack or block")
	}
	gateFillGraveyard(gs, 0, 5, "land")
	if !canAttackGS(gs, ao) || !canBlockGS(gs, atk, ao) {
		t.Fatal("8 permanent cards in the graveyard: The Ancient One may attack and block")
	}
}

func TestGraveyardGate_RiverSerpentCountsAllCards(t *testing.T) {
	gs := newFixtureGame(t)
	gs.Turn = 3
	rs := addBattlefieldWithAST(gs, 0, "River Serpent", 5, 5, graveyardGateAST(t, "River Serpent"), "creature", "serpent")
	atk := addBattlefield(gs, 1, "Grizzly Bears", 2, 2, "creature")
	gateFillGraveyard(gs, 0, 4, "instant")
	if canAttackGS(gs, rs) {
		t.Fatal("4 cards in the graveyard: River Serpent must not attack")
	}
	if !canBlockGS(gs, atk, rs) {
		t.Fatal("River Serpent's restriction is attack-only")
	}
	gateFillGraveyard(gs, 0, 1, "sorcery")
	if !canAttackGS(gs, rs) {
		t.Fatal("5 cards in the graveyard: River Serpent may attack")
	}
}
