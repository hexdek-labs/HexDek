package astload

import (
	"reflect"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// "target X or Y" keeps the whole type list in the targeted filter's base
// (the exporter kept only X). Real rows. A "... card" list names a card in
// a zone and is left alone; with two targets, only the one the list
// belongs to changes.
func TestTargetTypeOr_Bases(t *testing.T) {
	c, err := LoadReader(strings.NewReader(targetTypeOrRows))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		want []string // targeted filter bases, in order
	}{
		{"Naturalize", []string{"artifact or enchantment"}},
		{"Hero's Downfall", []string{"creature or planeswalker"}},
		{"Hard-Hitting Question", []string{"creature", "creature or planeswalker"}},
		{"Argivian Find", nil}, // a card in a graveyard: unchanged
	}
	for _, tc := range cases {
		card, ok := c.Get(tc.name)
		if !ok {
			t.Fatalf("%s not loaded", tc.name)
		}
		var fs []*gameast.Filter
		for _, ab := range card.Abilities {
			targetedFilters(reflect.ValueOf(ab), &fs, 0)
		}
		var got []string
		for _, f := range fs {
			got = append(got, f.Base)
		}
		if tc.want == nil {
			for _, b := range got {
				if strings.Contains(b, " or ") {
					t.Errorf("%s: base %q rewritten, want it left alone", tc.name, b)
				}
			}
			continue
		}
		if strings.Join(got, "|") != strings.Join(tc.want, "|") {
			t.Errorf("%s: targeted bases %q, want %q", tc.name, got, tc.want)
		}
	}
}

const targetTypeOrRows = `{"name": "Hero's Downfall", "oracle_text": "Destroy target creature or planeswalker.", "type_line": "Instant", "mana_cost": "{1}{B}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Hero's Downfall", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target creature or planeswalker"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Hard-Hitting Question", "oracle_text": "Target creature you control deals damage equal to its power to target creature or planeswalker you don't control.", "type_line": "Sorcery", "mana_cost": "{G}", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Hard-Hitting Question", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Fight", "kind": "fight", "a": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "b": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "target creature you control deals damage equal to its power to target creature or planeswalker you don't control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Argivian Find", "oracle_text": "Return target artifact or enchantment card from your graveyard to your hand.", "type_line": "Instant", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Argivian Find", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "owners_hand"}], "layer": null}, "raw": "return target artifact or enchantment card from your graveyard to your hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Liliana of the Veil", "oracle_text": "+1: Each player discards a card.\n−2: Target player sacrifices a creature.\n−6: Separate all permanents target player controls into two piles. That player sacrifices all permanents in the pile of their choice.", "type_line": "Legendary Planeswalker — Liliana", "mana_cost": "{1}{B}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Liliana of the Veil", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["+1"]}, "effect": {"__ast_type__": "Discard", "kind": "discard", "count": 1, "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "chosen_by": "discarder"}, "timing_restriction": null, "raw": "+1: each player discards a card"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−2"]}, "effect": {"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "target_player"}, "timing_restriction": null, "raw": "−2: target player sacrifices a creature"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−6"]}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["split piles"], "layer": null}, "timing_restriction": null, "raw": "−6: separate all permanents target player controls into two piles"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "chain_that_player_sacrifices", "args": ["that player sacrifices all permanents in the pile of their choice"], "layer": null}, "raw": "that player sacrifices all permanents in the pile of their choice"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Naturalize", "oracle_text": "Destroy target artifact or enchantment.", "type_line": "Instant", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Naturalize", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target artifact or enchantment"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Glorious Anthem", "oracle_text": "Creatures you control get +1/+1.", "type_line": "Enchantment", "mana_cost": "{1}{W}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Glorious Anthem", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [1, 1], "layer": null}, "raw": "creatures you control get +1/+1"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
