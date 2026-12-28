package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Long-tail stubs yield to the grammar (astload/long_tail_yield.go). The
// exporter now writes the grammar's abilities with the stub appended as a
// <yield:long-tail:slug> marker when the grammar parses the card cleanly. Rows below are
// what scripts/export_ast_dataset.py writes for these cards on this tree.
//
//   - no per_card handler (Control Magic, Lava Dart, Goblin Assault,
//     Winds of Rebuke): the stub is dropped and the grammar's abilities
//     are the card. On the 2026-10-16 prod export these four were inert.
//   - a per_card handler implements the card (Kykar): the stub and the
//     keywords stay, the grammar's other abilities are dropped, so the
//     handler and the AST never both fire.
const longTailYieldRows = `{"name": "Kykar, Zephyr Awakener", "oracle_text": "Flying\nWhenever you cast a noncreature spell, choose one —\n• Exile another target creature you control. Return that card to the battlefield under its owner's control at the beginning of the next end step.\n• Create a 1/1 white Spirit creature token with flying.", "type_line": "Legendary Creature — Bird Wizard", "mana_cost": "{2}{W}{U}", "cmc": 4.0, "colors": ["U", "W"], "ast": {"__ast_type__": "CardAST", "name": "Kykar, Zephyr Awakener", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "Modification", "kind": "exile_effect", "args": ["exile another target creature you control. return that card to the battlefield under its owner's control"], "layer": null}], "pick": 1, "or_more": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast a noncreature spell, choose one — • exile another target creature you control. return that card to the battlefield under its owner's control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "delayed_trigger", "args": ["at the beginning of the next end step"], "layer": null}, "raw": "at the beginning of the next end step"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [1, 1], "types": ["spirit"], "color": ["W"], "keywords": ["flying"], "is_copy_of": null, "legendary": false, "tapped": false}], "layer": null}, "raw": "• create a 1/1 white spirit creature token with flying"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["kykar_zephyr_awakener"], "layer": null}, "raw": "<yield:long-tail:kykar_zephyr_awakener>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Winds of Rebuke", "oracle_text": "Return target nonland permanent to its owner's hand. Each player mills two cards.", "type_line": "Instant", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Winds of Rebuke", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "permanent", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["non-land"]}, "to": "owners_hand"}], "layer": null}, "raw": "return target nonland permanent to its owner's hand"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["each player mills two cards"], "layer": null}, "raw": "each player mills two cards"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["winds_of_rebuke"], "layer": null}, "raw": "<yield:long-tail:winds_of_rebuke>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Control Magic", "oracle_text": "Enchant creature\nYou control enchanted creature.", "type_line": "Enchantment — Aura", "mana_cost": "{2}{U}{U}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Control Magic", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature", "args": [], "raw": "enchant creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "aura_control_swap", "args": ["creature"], "layer": null}, "raw": "you control enchanted creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["control_magic"], "layer": null}, "raw": "<yield:long-tail:control_magic>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Goblin Assault", "oracle_text": "At the beginning of your upkeep, create a 1/1 red Goblin creature token with haste.\nGoblin creatures attack each combat if able.", "type_line": "Enchantment", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Goblin Assault", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [1, 1], "types": ["goblin"], "color": ["R"], "keywords": ["haste"], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, create a 1/1 red goblin creature token with haste"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "forced_attack", "args": ["goblin creatures"], "layer": null}, "raw": "goblin creatures attack each combat if able"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["goblin_assault"], "layer": null}, "raw": "<yield:long-tail:goblin_assault>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Lava Dart", "oracle_text": "Lava Dart deals 1 damage to any target.\nFlashback—Sacrifice a Mountain. (You may cast this card from your graveyard for its flashback cost. Then exile it.)", "type_line": "Instant", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Lava Dart", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "layer": null}, "raw": "~ deals 1 damage to any target"}, {"__ast_type__": "Keyword", "name": "flashback", "args": ["sacrifice a mountain"], "raw": "flashback-sacrifice a mountain"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["lava_dart"], "layer": null}, "raw": "<yield:long-tail:lava_dart>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestLongTailStubYieldsToGrammar(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(longTailYieldRows))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name     string
		handled  bool
		wantKind string // an ability the card must have after load
	}{
		{"Control Magic", false, "aura_control_swap"},
		{"Lava Dart", false, "typed_spell_effect"},
		{"Goblin Assault", false, "triggered"},
		{"Winds of Rebuke", false, "typed_spell_effect"},
		{"Kykar, Zephyr Awakener", true, "custom"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := HasAnyHandler(tc.name); got != tc.handled {
				t.Fatalf("HasAnyHandler = %v, want %v", got, tc.handled)
			}
			ast, ok := c.Get(tc.name)
			if !ok {
				t.Fatal("not loaded")
			}
			var stubs, other int
			found := false
			for _, ab := range ast.Abilities {
				switch a := ab.(type) {
				case *gameast.Keyword:
					continue
				case *gameast.Static:
					if a.Modification != nil && a.Modification.ModKind == "custom" {
						stubs++
						if !strings.HasPrefix(a.Raw, "<long-tail:") {
							t.Errorf("kept stub raw %q, want its <long-tail:...> text restored", a.Raw)
						}
					} else {
						other++
					}
					if a.Modification != nil && a.Modification.ModKind == tc.wantKind {
						found = true
					}
				default:
					other++
					if ab.Kind() == tc.wantKind {
						found = true
					}
				}
			}
			if tc.handled {
				if stubs != 1 || other != 0 {
					t.Errorf("handler-owned card: %d stubs, %d grammar abilities; want the stub alone (no double fire)", stubs, other)
				}
			} else if stubs != 0 || other == 0 {
				t.Errorf("unhandled card: %d stubs, %d grammar abilities; want the grammar's abilities and no stub", stubs, other)
			}
			if !found {
				t.Errorf("missing a %q ability", tc.wantKind)
			}
		})
	}
}
