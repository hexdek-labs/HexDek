package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r18 g1702 #630/#643 and r19 g1802 #226/#343: Combat Research on a
// legendary creature (Lyse Hext, Ragost) never gave its +1/+1. "As long as
// enchanted/equipped creature is <X>, it ..." registered only when <X> was
// a colour. Table over verbatim prod rows at a 4-seat table: each
// attachment on a creature that meets its subject and on one that doesn't.
func TestAttachedSubjectGates(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(attachedGateRows))
	if err != nil {
		t.Fatal(err)
	}
	type bearer struct {
		types  []string
		colors []string
	}
	legend := bearer{[]string{"legendary", "creature", "human", "monk"}, []string{"W"}}
	human := bearer{[]string{"creature", "human", "soldier"}, []string{"W"}}
	angel := bearer{[]string{"creature", "angel"}, []string{"W"}}
	plain := bearer{[]string{"creature", "elf"}, []string{"G"}}
	black := bearer{[]string{"creature", "zombie"}, []string{"B"}}
	cases := []struct {
		name  string
		meets bearer
		kws   []string
	}{
		{"Combat Research", legend, nil},
		{"Sharpened Pitchfork", human, nil},
		{"Heavy Mattock", human, nil}, // +1/+1, and an additional +1/+1 for a Human
		{"Butcher's Cleaver", human, []string{"lifelink"}},
		{"Champion's Helm", legend, []string{"hexproof"}},
		{"Bladed Bracers", angel, []string{"vigilance"}},
		{"Hero's Heirloom", legend, []string{"trample", "haste"}},
		{"Edge of the Divinity", black, nil},
	}
	put := func(name string, b bearer) (*GameState, *Permanent) {
		gs := NewGameState(4, rand.New(rand.NewSource(33)), nil)
		ast, ok := corpus.Get(name)
		if !ok {
			t.Fatalf("no row %q", name)
		}
		c := &Permanent{Card: &Card{Name: "Bearer", Owner: 0, Types: b.types, Colors: b.colors, BasePower: 2, BaseToughness: 2},
			Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, c)
		a := &Permanent{Card: &Card{Name: name, AST: ast, Owner: 0, Types: []string{"artifact", "equipment"}},
			Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		a.AttachedTo = c
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, a)
		RegisterContinuousEffectsForPermanent(gs, a)
		gs.InvalidateCharacteristicsCache()
		return gs, c
	}
	for _, tc := range cases {
		// Unconditional parts of the same card (Pitchfork's first strike,
		// Mattock's +1/+1, Cleaver's +3/+0) apply to both bearers; the gated
		// part is the difference between them.
		gsM, met := put(tc.name, tc.meets)
		gsU, unmet := put(tc.name, plain)
		if d := (gsM.PowerOf(met) - 2) - (gsU.PowerOf(unmet) - 2); d != gatedPow(tc.name) {
			t.Errorf("%s: gated power bonus %d, want %d (met %d/%d, unmet %d/%d)", tc.name, d, gatedPow(tc.name),
				gsM.PowerOf(met), gsM.ToughnessOf(met), gsU.PowerOf(unmet), gsU.ToughnessOf(unmet))
		}
		if d := (gsM.ToughnessOf(met) - 2) - (gsU.ToughnessOf(unmet) - 2); d != gatedTough(tc.name) {
			t.Errorf("%s: gated toughness bonus %d, want %d", tc.name, d, gatedTough(tc.name))
		}
		for _, kw := range tc.kws {
			if !gsM.HasKeywordOf(met, kw) {
				t.Errorf("%s: bearer meeting the condition lacks %s", tc.name, kw)
			}
			if gsU.HasKeywordOf(unmet, kw) {
				t.Errorf("%s: bearer not meeting the condition has %s", tc.name, kw)
			}
		}
	}
}

// gatedPow/gatedTough are the conditional halves only.
func gatedPow(name string) int {
	switch name {
	case "Combat Research", "Sharpened Pitchfork", "Heavy Mattock":
		return 1
	case "Edge of the Divinity":
		return 2
	}
	return 0
}

func gatedTough(name string) int {
	switch name {
	case "Combat Research", "Sharpened Pitchfork", "Heavy Mattock", "Edge of the Divinity":
		return 1
	}
	return 0
}

const attachedGateRows = `{"name": "Edge of the Divinity", "oracle_text": "Enchant creature\nAs long as enchanted creature is white, it gets +1/+2.\nAs long as enchanted creature is black, it gets +2/+1.", "type_line": "Enchantment — Aura", "mana_cost": "{W/B}", "cmc": 1.0, "colors": ["B", "W"], "ast": {"__ast_type__": "CardAST", "name": "Edge of the Divinity", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature", "args": [], "raw": "enchant creature"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as enchanted creature is white, it gets +1/+2"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as enchanted creature is white, it gets +1/+2"], "layer": null}, "raw": "as long as enchanted creature is white, it gets +1/+2"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as enchanted creature is black, it gets +2/+1"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as enchanted creature is black, it gets +2/+1"], "layer": null}, "raw": "as long as enchanted creature is black, it gets +2/+1"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Bladed Bracers", "oracle_text": "Equipped creature gets +1/+1.\nAs long as equipped creature is a Human or an Angel, it has vigilance.\nEquip {2} ({2}: Attach to target creature you control. Equip only as a sorcery.)", "type_line": "Artifact — Equipment", "mana_cost": "{1}", "cmc": 1.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Bladed Bracers", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "equip_buff", "args": [1, 1, {"__ast_type__": "Filter", "base": "equipped_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "equipped creature gets +1/+1"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as equipped creature is a human or an angel, it has vigilance"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as equipped creature is a human or an angel, it has vigilance"], "layer": null}, "raw": "as long as equipped creature is a human or an angel, it has vigilance"}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{2}"], "raw": "equip {2}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Sharpened Pitchfork", "oracle_text": "Equipped creature has first strike.\nAs long as equipped creature is a Human, it gets +1/+1.\nEquip {1}", "type_line": "Artifact — Equipment", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Sharpened Pitchfork", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "equip_grant", "args": ["first strike", {"__ast_type__": "Filter", "base": "equipped_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "equipped creature has first strike"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as equipped creature is a human, it gets +1/+1"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as equipped creature is a human, it gets +1/+1"], "layer": null}, "raw": "as long as equipped creature is a human, it gets +1/+1"}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{1}"], "raw": "equip {1}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Butcher's Cleaver", "oracle_text": "Equipped creature gets +3/+0.\nAs long as equipped creature is a Human, it has lifelink.\nEquip {3}", "type_line": "Artifact — Equipment", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Butcher's Cleaver", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "equip_buff", "args": [3, 0, {"__ast_type__": "Filter", "base": "equipped_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "equipped creature gets +3/+0"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as equipped creature is a human, it has lifelink"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as equipped creature is a human, it has lifelink"], "layer": null}, "raw": "as long as equipped creature is a human, it has lifelink"}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{3}"], "raw": "equip {3}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Champion's Helm", "oracle_text": "Equipped creature gets +2/+2.\nAs long as equipped creature is legendary, it has hexproof. (It can't be the target of spells or abilities your opponents control.)\nEquip {1}", "type_line": "Artifact — Equipment", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Champion's Helm", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "equip_buff", "args": [2, 2, {"__ast_type__": "Filter", "base": "equipped_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "equipped creature gets +2/+2"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as equipped creature is legendary, it has hexproof"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as equipped creature is legendary, it has hexproof"], "layer": null}, "raw": "as long as equipped creature is legendary, it has hexproof"}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{1}"], "raw": "equip {1}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Heavy Mattock", "oracle_text": "Equipped creature gets +1/+1.\nAs long as equipped creature is a Human, it gets an additional +1/+1.\nEquip {2} ({2}: Attach to target creature you control. Equip only as a sorcery.)", "type_line": "Artifact — Equipment", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Heavy Mattock", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "equip_buff", "args": [1, 1, {"__ast_type__": "Filter", "base": "equipped_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "equipped creature gets +1/+1"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as equipped creature is a human, it gets an additional +1/+1"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as equipped creature is a human, it gets an additional +1/+1"], "layer": null}, "raw": "as long as equipped creature is a human, it gets an additional +1/+1"}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{2}"], "raw": "equip {2}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Hero's Heirloom", "oracle_text": "Equipped creature gets +2/+1.\nAs long as equipped creature is legendary, it has trample and haste.\nEquip {2}", "type_line": "Artifact — Equipment", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Hero's Heirloom", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "equip_buff", "args": [2, 1, {"__ast_type__": "Filter", "base": "equipped_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "equipped creature gets +2/+1"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as equipped creature is legendary, it has trample and haste"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as equipped creature is legendary, it has trample and haste"], "layer": null}, "raw": "as long as equipped creature is legendary, it has trample and haste"}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{2}"], "raw": "equip {2}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Combat Research", "oracle_text": "Enchant creature\nEnchanted creature has \"Whenever this creature deals combat damage to a player, draw a card.\"\nAs long as enchanted creature is legendary, it gets +1/+1 and has ward {1}. (Whenever enchanted creature becomes the target of a spell or ability an opponent controls, counter it unless that player pays {1}.)", "type_line": "Enchantment — Aura", "mana_cost": "{U}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Combat Research", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature", "args": [], "raw": "enchant creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "aura_inline_ability", "args": ["whenever this creature deals combat damage to a player, draw a card.", {"__ast_type__": "Filter", "base": "enchanted_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "enchanted creature has \"whenever this creature deals combat damage to a player, draw a card.\""}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as enchanted creature is legendary, it gets +1/+1 and has ward {1}"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as enchanted creature is legendary, it gets +1/+1 and has ward {1}"], "layer": null}, "raw": "as long as enchanted creature is legendary, it gets +1/+1 and has ward {1}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
