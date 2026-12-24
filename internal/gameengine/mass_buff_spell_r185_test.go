package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1191 remainder — "attacking creatures get +X/+0 and gain <kw> until end
// of turn" (Stampede, Rally the Forces, Volcanic Rush). The exported typed
// body is a single Buff with quantifier "one" (only one attacker was pumped)
// and no keyword grant. Rows are the 2026-10 export's lines verbatim.
const massBuffRows = `
{"name": "Titanic Ultimatum", "oracle_text": "Until end of turn, creatures you control get +5/+5 and gain first strike, trample, and lifelink.", "type_line": "Sorcery", "mana_cost": "{R}{R}{G}{G}{G}{W}{W}", "cmc": 7.0, "colors": ["G", "R", "W"], "ast": {"__ast_type__": "CardAST", "name": "Titanic Ultimatum", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Buff", "kind": "buff", "power": 5, "toughness": 5, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "each", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "first strike", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "each", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "trample", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "each", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "lifelink", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "each", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}]}], "layer": null}, "raw": "until end of turn, creatures you control get +5/+5 and gain first strike, trample, and lifelink"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Rally the Forces", "oracle_text": "Attacking creatures get +1/+0 and gain first strike until end of turn.", "type_line": "Instant", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Rally the Forces", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Buff", "kind": "buff", "power": 1, "toughness": 0, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["attacking"]}, "duration": "until_end_of_turn"}], "layer": null}, "raw": "attacking creatures get +1/+0 and gain first strike until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Stampede", "oracle_text": "Attacking creatures get +1/+0 and gain trample until end of turn.", "type_line": "Instant", "mana_cost": "{1}{G}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Stampede", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Buff", "kind": "buff", "power": 1, "toughness": 0, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["attacking"]}, "duration": "until_end_of_turn"}], "layer": null}, "raw": "attacking creatures get +1/+0 and gain trample until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Volcanic Rush", "oracle_text": "Attacking creatures get +2/+0 and gain trample until end of turn.", "type_line": "Instant", "mana_cost": "{4}{R}", "cmc": 5.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Volcanic Rush", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Buff", "kind": "buff", "power": 2, "toughness": 0, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["attacking"]}, "duration": "until_end_of_turn"}], "layer": null}, "raw": "attacking creatures get +2/+0 and gain trample until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestMassBuffSpell_AllAttackersGetPumpAndKeyword(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(massBuffRows)))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, kw string
		pow      int
	}{
		{"Stampede", "trample", 1},
		{"Rally the Forces", "first strike", 1},
		{"Volcanic Rush", "trample", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ast, ok := c.Get(tc.name)
			if !ok {
				t.Fatalf("%s missing from fixture", tc.name)
			}
			gs := newFixtureGame(t)
			a := addBattlefield(gs, 0, "A", 2, 2, "creature")
			b := addBattlefield(gs, 0, "B", 2, 2, "creature")
			home := addBattlefield(gs, 0, "Home", 2, 2, "creature")
			gs.Phase, gs.Step = "combat", "declare_blockers"
			setPermFlag(a, flagAttacking, true)
			setPermFlag(b, flagAttacking, true)
			card := &Card{Name: tc.name, AST: ast, Types: []string{"instant"}, Owner: 0}
			gs.Seats[0].Hand = []*Card{card}
			gs.Seats[0].ManaPool = 6
			if err := CastSpell(gs, 0, card, nil); err != nil {
				t.Fatal(err)
			}
			DrainStack(gs)
			gs.InvalidateCharacteristicsCache()
			for _, p := range []*Permanent{a, b} {
				if got := gs.PowerOf(p); got != 2+tc.pow {
					t.Errorf("attacker %s power %d, want %d", p.Card.Name, got, 2+tc.pow)
				}
				if !gs.HasKeywordOf(p, tc.kw) {
					t.Errorf("attacker %s lacks %s", p.Card.Name, tc.kw)
				}
			}
			if gs.PowerOf(home) != 2 || gs.HasKeywordOf(home, tc.kw) {
				t.Errorf("non-attacking creature changed: power %d, %s=%v", gs.PowerOf(home), tc.kw, gs.HasKeywordOf(home, tc.kw))
			}
		})
	}
}

// Control: Titanic Ultimatum's exported body is already a Buff + grants
// Sequence and must be left alone.
func TestMassBuffSpell_SequenceUnchanged(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(massBuffRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Titanic Ultimatum")
	gs := newFixtureGame(t)
	bear := addBattlefield(gs, 0, "Bear", 2, 2, "creature")
	card := &Card{Name: "Titanic Ultimatum", AST: ast, Types: []string{"sorcery"}, Owner: 0}
	gs.Seats[0].Hand = []*Card{card}
	gs.Seats[0].ManaPool = 9
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	gs.InvalidateCharacteristicsCache()
	if gs.PowerOf(bear) != 7 || !gs.HasKeywordOf(bear, "trample") || !gs.HasKeywordOf(bear, "lifelink") {
		t.Fatalf("Titanic Ultimatum: power %d trample=%v lifelink=%v", gs.PowerOf(bear), gs.HasKeywordOf(bear, "trample"), gs.HasKeywordOf(bear, "lifelink"))
	}
}
