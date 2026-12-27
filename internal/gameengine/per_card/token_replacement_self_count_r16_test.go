package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Verbatim prod rows.
const helmSelfCountR16Rows = `{"name": "Peregrin Took", "oracle_text": "If one or more tokens would be created under your control, those tokens plus an additional Food token are created instead. (It's an artifact with \"{2}, {T}, Sacrifice this token: You gain 3 life.\")\nSacrifice three Foods: Draw a card.", "type_line": "Legendary Creature — Halfling Citizen", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Peregrin Took", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "replacement_static", "args": ["if one or more tokens would be created"], "layer": null}, "raw": "if one or more tokens would be created under your control, those tokens plus an additional food token are created instead"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "foods", "quantifier": "one", "count": 3, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "sacrifice three foods: draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mechanized Production", "oracle_text": "Enchant artifact you control\nAt the beginning of your upkeep, create a token that's a copy of enchanted artifact. Then if you control eight or more artifacts with the same name as one another, you win the game.", "type_line": "Enchantment — Aura", "mana_cost": "{2}{U}{U}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Mechanized Production", "abilities": [{"__ast_type__": "Keyword", "name": "enchant artifact you control", "args": [], "raw": "enchant artifact you control"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "CopyPermanent", "kind": "copy_permanent", "target": {"__ast_type__": "Filter", "base": "enchanted", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "as_token": true}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["you control eight or more artifacts with the same name as one another"]}, "body": {"__ast_type__": "WinGame", "kind": "win_game", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}]}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, create a token that's a copy of enchanted artifact. then if you control eight or more artifacts with the same name as one another, you win the game"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Stridehangar Automaton", "oracle_text": "Thopters you control get +1/+1.\nIf one or more artifact tokens would be created under your control, those tokens plus an additional 1/1 colorless Thopter artifact creature token with flying are created instead.", "type_line": "Artifact Creature — Construct", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Stridehangar Automaton", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["thopters you control get +1/+1"], "layer": null}, "raw": "thopters you control get +1/+1"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["one or more artifact tokens would be created under your control", "those tokens plus an additional 1/1 colorless thopter artifact creature token with flying are created instead"], "layer": null}, "raw": "if one or more artifact tokens would be created under your control, those tokens plus an additional 1/1 colorless thopter artifact creature token with flying are created instead"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Worldwalker Helm", "oracle_text": "If you would create one or more artifact tokens, instead create those tokens plus an additional Map token. (It's an artifact with \"{1}, {T}, Sacrifice this token: Target creature you control explores. Activate only as a sorcery.\")\n{1}{U}, {T}: Create a token that's a copy of target artifact token you control.", "type_line": "Artifact", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Worldwalker Helm", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["you would create one or more artifact tokens", "instead create those tokens plus an additional map token"], "layer": null}, "raw": "if you would create one or more artifact tokens, instead create those tokens plus an additional map token"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": [], "color": [], "keywords": [], "is_copy_of": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "{1}{u}, {t}: create a token that's a copy of target artifact token you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func r16CountNamed(gs *gameengine.GameState, seat int, name string) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p.Card != nil && strings.HasPrefix(p.Card.DisplayName(), name) {
			n++
		}
	}
	return n
}

// Tape r16 g1504 T17-T21: Mechanized Production enchanted S2's Worldwalker
// Helm, so each upkeep made a token copy of the Helm. The Helm token being
// created applied its own "instead create those tokens plus an additional
// Map" to the event that made it, so 1, 2 and 3 Helms made 2, 3 and 4 Maps
// (9 instead of 6), and Mechanized Production won on a turn when only 6
// Maps should have existed. A replacement effect has to exist before the
// event it modifies.
func TestWorldwalkerHelmR16_TokenCopyDoesNotReplaceItsOwnCreation(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(helmSelfCountR16Rows))
	if err != nil {
		t.Fatal(err)
	}
	helmAST, _ := corpus.Get("Worldwalker Helm")
	mpAST, _ := corpus.Get("Mechanized Production")
	gs := newGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 17, 2, "beginning", "upkeep"
	helm := addPerm(gs, 2, "Worldwalker Helm", "artifact")
	helm.Card.AST = helmAST
	mp := addPerm(gs, 2, "Mechanized Production", "enchantment", "aura")
	mp.Card.AST = mpAST
	mp.AttachedTo = helm

	for upkeep, wantMaps := range []int{1, 3, 6} {
		gameengine.FirePhaseTriggers(gs, "beginning", "upkeep")
		gameengine.DrainStack(gs)
		if got := r16CountNamed(gs, 2, "Worldwalker Helm"); got != upkeep+2 {
			t.Fatalf("upkeep %d: %d Worldwalker Helms, want %d", upkeep+1, got, upkeep+2)
		}
		if got := r16CountNamed(gs, 2, "Map"); got != wantMaps {
			t.Fatalf("upkeep %d: %d Maps, want %d (one per Helm that was on the battlefield before the copy was made)", upkeep+1, got, wantMaps)
		}
	}
}

// The same holds for Stridehangar Automaton's "those tokens plus an
// additional Thopter" replacement: a token copy of the Automaton adds no
// Thopter to the event that created it.
func TestStridehangarR16_TokenCopyDoesNotReplaceItsOwnCreation(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(helmSelfCountR16Rows))
	if err != nil {
		t.Fatal(err)
	}
	saAST, _ := corpus.Get("Stridehangar Automaton")
	mpAST, _ := corpus.Get("Mechanized Production")
	gs := newGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 17, 1, "beginning", "upkeep"
	sa := addPerm(gs, 1, "Stridehangar Automaton", "artifact", "creature", "construct")
	sa.Card.AST = saAST
	sa.Card.BasePower, sa.Card.BaseToughness = 2, 2
	mp := addPerm(gs, 1, "Mechanized Production", "enchantment", "aura")
	mp.Card.AST = mpAST
	mp.AttachedTo = sa

	gameengine.FirePhaseTriggers(gs, "beginning", "upkeep")
	gameengine.DrainStack(gs)
	if got := r16CountNamed(gs, 1, "Stridehangar Automaton"); got != 2 {
		t.Fatalf("%d Automatons, want 2", got)
	}
	if got := r16CountNamed(gs, 1, "Thopter"); got != 1 {
		t.Fatalf("%d Thopters, want 1 (only the Automaton already on the battlefield adds one)", got)
	}
}
