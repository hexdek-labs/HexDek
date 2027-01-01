package astload

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// The exporter now writes a bare modal spell line as a Choice (Tooth and
// Nail, with its entwine keyword) and Hullbreaker Horror's "choose up to
// one" cast trigger as modal_header_typed. Rows from a candidate export
// with that parser (scripts/test_modal_line_choice.py); the loader reads
// both shapes.
func TestLoad_ModalLineExportsAsChoice(t *testing.T) {
	c, err := LoadReader(strings.NewReader(modalLineRows))
	if err != nil {
		t.Fatal(err)
	}
	tn, ok := c.Get("Tooth and Nail")
	if !ok {
		t.Fatal("Tooth and Nail missing")
	}
	var choice *gameast.Choice
	entwine := false
	for _, ab := range tn.Abilities {
		switch a := ab.(type) {
		case *gameast.Static:
			if a.Modification != nil && a.Modification.ModKind == "typed_spell_effect" && len(a.Modification.Args) > 0 {
				choice, _ = a.Modification.Args[0].(*gameast.Choice)
			}
		case *gameast.Keyword:
			entwine = entwine || a.Name == "entwine"
		}
	}
	if choice == nil || len(choice.Options) != 2 || !entwine {
		t.Errorf("Tooth and Nail: choice=%v entwine=%v, want a two-mode Choice and an entwine keyword", choice, entwine)
	}
	hh, ok := c.Get("Hullbreaker Horror")
	if !ok {
		t.Fatal("Hullbreaker Horror missing")
	}
	header := false
	for _, ab := range hh.Abilities {
		if tr, ok := ab.(*gameast.Triggered); ok {
			if me, ok := tr.Effect.(*gameast.ModificationEffect); ok && me.ModKind == "modal_header_typed" {
				header = true
			}
		}
	}
	if !header {
		t.Errorf("Hullbreaker Horror's cast trigger is not a modal_header_typed header")
	}
}

const modalLineRows = `{"name": "Tooth and Nail", "oracle_text": "Choose one —\n• Search your library for up to two creature cards, reveal them, put them into your hand, then shuffle.\n• Put up to two creature cards from your hand onto the battlefield.\nEntwine {2} (Choose both if you pay the entwine cost.)", "type_line": "Sorcery", "mana_cost": "{5}{G}{G}", "cmc": 7.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Tooth and Nail", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "up_to_n", "count": 2, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "hand", "count": 1, "optional": false, "shuffle_after": true, "reveal": false, "rest": null}, {"__ast_type__": "Modification", "kind": "put_effect", "args": ["put up to two creature cards from your hand onto the battlefield"], "layer": null}], "pick": 1, "or_more": false}], "layer": null}, "raw": "choose one — • search your library for up to two creature cards, reveal them, put them into your hand, then shuffle. ; • put up to two creature cards from your hand onto the battlefield"}, {"__ast_type__": "Keyword", "name": "entwine", "args": ["{2}"], "raw": "entwine {2}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Hullbreaker Horror", "oracle_text": "Flash\nThis spell can't be countered.\nWhenever you cast a spell, choose up to one —\n• Return target spell you don't control to its owner's hand.\n• Return target nonland permanent to its owner's hand.", "type_line": "Creature — Kraken Horror", "mana_cost": "{5}{U}{U}", "cmc": 7.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Hullbreaker Horror", "abilities": [{"__ast_type__": "Keyword", "name": "flash", "args": [], "raw": "flash"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["uncounterable"], "layer": null}, "raw": "this spell can't be countered"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_any", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "modal_header_typed", "args": ["up_to", 1], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast a spell, choose up to one -"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "spell", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "owners_hand"}], "layer": null}, "raw": "• return target spell you don't control to its owner's hand"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "permanent", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["non-land"]}, "to": "owners_hand"}], "layer": null}, "raw": "• return target nonland permanent to its owner's hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
