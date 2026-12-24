package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Two per_card handlers did their card's effect and the parsed ability did
// it again (tape review r3):
//   - The Ancient One: one {2}{U}{B} activation drew and discarded twice
//     (g204 #526-#534).
//   - Solemn Simulacrum: its handler drew on a would_die replacement, then
//     the parsed "when this creature dies, you may draw a card" drew again
//     (g202 #970-#984).
// Rows are verbatim prod ast_dataset.jsonl entries.
const doubleEffectRows = `
{"name": "Solemn Simulacrum", "oracle_text": "When this creature enters, you may search your library for a basic land card, put that card onto the battlefield tapped, then shuffle.\nWhen this creature dies, you may draw a card.", "type_line": "Artifact Creature — Golem", "mana_cost": "{4}", "cmc": 4.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Solemn Simulacrum", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "basic_land_card", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "battlefield_tapped", "count": 1, "optional": false, "shuffle_after": true, "reveal": false, "rest": null}}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, you may search your library for a basic land card, put that card onto the battlefield tapped, then shuffle"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "die", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature dies, you may draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "The Ancient One", "oracle_text": "Descend 8 — The Ancient One can't attack or block unless there are eight or more permanent cards in your graveyard.\n{2}{U}{B}: Draw a card, then discard a card. When you discard a card this way, target player mills cards equal to its mana value.", "type_line": "Legendary Creature — Spirit God", "mana_cost": "{U}{B}", "cmc": 2.0, "colors": ["B", "U"], "ast": {"__ast_type__": "CardAST", "name": "The Ancient One", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["descend 8 - ~ can't attack or block unless there are eight or more permanent cards in your graveyard"], "layer": null}, "raw": "descend 8 - ~ can't attack or block unless there are eight or more permanent cards in your graveyard"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Discard", "kind": "discard", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "chosen_by": "controller"}]}, "timing_restriction": null, "raw": "{2}{u}{b}: draw a card, then discard a card"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "you_action", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["a card this way, target player mills cards equal to its mana value"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when you discard a card this way, target player mills cards equal to its mana value"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func doubleEffectAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(doubleEffectRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return ast
}

func libCards(owner int, names ...string) []*gameengine.Card {
	out := []*gameengine.Card{}
	for _, n := range names {
		out = append(out, &gameengine.Card{Name: n, Owner: owner, Types: []string{"land"}})
	}
	return out
}

func TestTheAncientOne_OneActivationLootsOnce(t *testing.T) {
	gs := newGame(t, 2)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	seat := gs.Seats[0]
	ast := doubleEffectAST(t, "The Ancient One")
	ao := addPerm(gs, 0, "The Ancient One", "creature", "legendary")
	ao.Card.AST = ast
	seat.Library = libCards(0, "Swamp", "Island", "Forest", "Plains")
	seat.Hand = libCards(0, "Mountain")
	idx := -1
	for i, ab := range ast.Abilities {
		if _, ok := ab.(*gameast.Activated); ok {
			idx = i
			break
		}
	}
	pool := gameengine.EnsureTypedPool(seat)
	*pool = gameengine.ColoredManaPool{Any: 4}
	seat.ManaPool = 4
	if err := gameengine.ActivateAbility(gs, 0, ao, idx, nil); err != nil {
		t.Fatal(err)
	}
	gameengine.DrainStack(gs)
	if got := 4 - len(seat.Library); got != 1 {
		t.Errorf("one activation drew %d cards, want 1", got)
	}
	discarded := 0
	for _, c := range seat.Graveyard {
		if c.Owner == 0 && cardHasType(c, "land") {
			discarded++
		}
	}
	if discarded != 1 {
		t.Errorf("one activation discarded %d cards, want 1", discarded)
	}
}

func TestSolemnSimulacrum_DiesDrawsOnce(t *testing.T) {
	gs := newGame(t, 2)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	seat := gs.Seats[0]
	seat.Library = libCards(0, "Island", "Swamp", "Forest", "Plains")
	solemn := &gameengine.Card{Name: "Solemn Simulacrum", Owner: 0, Types: []string{"artifact", "creature", "golem"},
		BasePower: 2, BaseToughness: 2, AST: doubleEffectAST(t, "Solemn Simulacrum")}
	seat.Hand = []*gameengine.Card{solemn}
	gameengine.MoveCard(gs, solemn, 0, "hand", "battlefield", "test")
	gameengine.DrainStack(gs)
	var perm *gameengine.Permanent
	for _, p := range seat.Battlefield {
		if p.Card == solemn {
			perm = p
		}
	}
	if perm == nil {
		t.Fatal("Solemn Simulacrum not on the battlefield")
	}
	hand := len(seat.Hand)
	gameengine.SacrificePermanent(gs, perm, "test")
	gameengine.DrainStack(gs)
	if got := len(seat.Hand) - hand; got != 1 {
		t.Errorf("Solemn Simulacrum dying drew %d cards, want 1", got)
	}
}
