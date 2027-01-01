package astload

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// A modal spell's mass mode keeps the rider it prints after "all" /
// "each" (modal_mass_riders.go; power/toughness riders are
// stat_qualifiers.go). Rows from a candidate export that moves these
// cards from text to a Choice (not yet live).
func TestModalMassRiders(t *testing.T) {
	c, err := LoadReader(strings.NewReader(modalMassRows))
	if err != nil {
		t.Fatal(err)
	}
	massOf := func(name string, mode int) *gameast.Filter {
		t.Helper()
		ast, ok := c.Get(name)
		if !ok {
			t.Fatalf("%s missing", name)
		}
		for _, ab := range ast.Abilities {
			st, ok := ab.(*gameast.Static)
			if !ok || st.Modification == nil || len(st.Modification.Args) == 0 {
				continue
			}
			ch, ok := st.Modification.Args[0].(*gameast.Choice)
			if !ok || mode >= len(ch.Options) {
				continue
			}
			switch e := ch.Options[mode].(type) {
			case *gameast.Damage:
				return &e.Target
			case *gameast.Destroy:
				return &e.Target
			}
		}
		t.Fatalf("%s mode %d: no mass filter", name, mode)
		return nil
	}
	has := func(f *gameast.Filter, x string) bool {
		for _, e := range f.Extra {
			if e == x {
				return true
			}
		}
		return false
	}
	if f := massOf("Take Down", 1); !has(f, "flying") {
		t.Errorf("Take Down 'each creature with flying': extra %v, want flying", f.Extra)
	}
	if f := massOf("Hurly-Burly", 0); !has(f, "without_flying") {
		t.Errorf("Hurly-Burly 'each creature without flying': extra %v, want without_flying", f.Extra)
	}
	if f := massOf("Hurly-Burly", 1); !has(f, "flying") {
		t.Errorf("Hurly-Burly 'each creature with flying': extra %v, want flying", f.Extra)
	}
	if f := massOf("Artistic Process", 1); !f.OpponentControls {
		t.Errorf("Artistic Process 'each creature you don't control': opponent_controls not set")
	}
	if f := massOf("Brotherhood's End", 0); f.Base != "creature or planeswalker" {
		t.Errorf("Brotherhood's End 'each creature and each planeswalker': base %q", f.Base)
	}
	if f := massOf("Crux of Fate", 1); f.Base != "creature" || !has(f, "non-dragon") {
		t.Errorf("Crux of Fate 'all non-Dragon creatures': base %q extra %v", f.Base, f.Extra)
	}
	if f := massOf("Crux of Fate", 0); f.Base != "creature" || len(f.CreatureTypes) != 1 || f.CreatureTypes[0] != "dragon" {
		t.Errorf("Crux of Fate 'all Dragon creatures': base %q types %v", f.Base, f.CreatureTypes)
	}
	if f := massOf("Cleansing Nova", 1); f.Base != "artifact or enchantment" {
		t.Errorf("Cleansing Nova 'all artifacts and enchantments': base %q", f.Base)
	}
	if f := massOf("Solar Tide", 0); !has(f, "power<=2") {
		t.Errorf("Solar Tide mode 1: extra %v, want power<=2", f.Extra)
	}
	if f := massOf("Solar Tide", 1); !has(f, "power>=3") {
		t.Errorf("Solar Tide mode 2: extra %v, want power>=3", f.Extra)
	}
}

const modalMassRows = `{"name": "Take Down", "oracle_text": "Choose one —\n• Take Down deals 4 damage to target creature with flying.\n• Take Down deals 1 damage to each creature with flying.", "type_line": "Sorcery", "mana_cost": "{G}", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Take Down", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "Damage", "kind": "damage", "amount": 4, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "pick": 1, "or_more": false}], "layer": null}, "raw": "choose one — • ~ deals 4 damage to target creature with flying. ; • ~ deals 1 damage to each creature with flying"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Artistic Process", "oracle_text": "Choose one —\n• Artistic Process deals 6 damage to target creature.\n• Artistic Process deals 2 damage to each creature you don't control.\n• Create a 3/3 blue and red Elemental creature token with flying. It gains haste until end of turn.", "type_line": "Sorcery", "mana_cost": "{3}{R}{R}", "cmc": 5.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Artistic Process", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "Damage", "kind": "damage", "amount": 6, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, {"__ast_type__": "Damage", "kind": "damage", "amount": 2, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["create a 3/3 blue and red elemental creature token with flying. it gains haste until end of turn"], "layer": null}], "pick": 1, "or_more": false}], "layer": null}, "raw": "choose one — • ~ deals 6 damage to target creature. ; • ~ deals 2 damage to each creature you don't control. ; • create a 3/3 blue and red elemental creature token with flying. it gains haste until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Solar Tide", "oracle_text": "Choose one —\n• Destroy all creatures with power 2 or less.\n• Destroy all creatures with power 3 or greater.\nEntwine—Sacrifice two lands. (Choose both if you pay the entwine cost.)", "type_line": "Sorcery", "mana_cost": "{4}{W}{W}", "cmc": 6.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Solar Tide", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "pick": 1, "or_more": false}], "layer": null}, "raw": "choose one — • destroy all creatures with power 2 or less. ; • destroy all creatures with power 3 or greater"}, {"__ast_type__": "Keyword", "name": "entwine", "args": ["sacrifice two lands"], "raw": "entwine-sacrifice two lands"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Hurly-Burly", "oracle_text": "Choose one —\n• Hurly-Burly deals 1 damage to each creature without flying.\n• Hurly-Burly deals 1 damage to each creature with flying.", "type_line": "Sorcery", "mana_cost": "{1}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Hurly-Burly", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "pick": 1, "or_more": false}], "layer": null}, "raw": "choose one — • ~ deals 1 damage to each creature without flying. ; • ~ deals 1 damage to each creature with flying"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Crux of Fate", "oracle_text": "Choose one —\n• Destroy all Dragon creatures.\n• Destroy all non-Dragon creatures.", "type_line": "Sorcery", "mana_cost": "{3}{B}{B}", "cmc": 5.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Crux of Fate", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "dragon", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "non", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "pick": 1, "or_more": false}], "layer": null}, "raw": "choose one — • destroy all dragon creatures. ; • destroy all non-dragon creatures"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Cleansing Nova", "oracle_text": "Choose one —\n• Destroy all creatures.\n• Destroy all artifacts and enchantments.", "type_line": "Sorcery", "mana_cost": "{3}{W}{W}", "cmc": 5.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Cleansing Nova", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "pick": 1, "or_more": false}], "layer": null}, "raw": "choose one — • destroy all creatures. ; • destroy all artifacts and enchantments"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Brotherhood's End", "oracle_text": "Choose one —\n• Brotherhood's End deals 3 damage to each creature and each planeswalker.\n• Destroy all artifacts with mana value 3 or less.", "type_line": "Sorcery", "mana_cost": "{1}{R}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Brotherhood's End", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "Damage", "kind": "damage", "amount": 3, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "pick": 1, "or_more": false}], "layer": null}, "raw": "choose one — • ~ deals 3 damage to each creature and each planeswalker. ; • destroy all artifacts with mana value 3 or less"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
