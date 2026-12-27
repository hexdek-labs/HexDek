package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "If that spell is countered this way, exile it instead of putting it
// into its owner's graveyard." The exporter files the rider as a
// replacement_static nothing read, so the countered card went to its
// owner's graveyard (Dissipate, Void Shatter, Deny Existence, Syncopate,
// No More Lies + ~12). astload counter_unless.go binds it to the card's
// counter. 4 seats; verbatim prod ast_dataset.jsonl rows.

func TestCounterExileRider_CounteredCardIsExiled(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(counterExileRiderRows)))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		x    int
	}{
		{"Dissipate", 0},
		{"Void Shatter", 0},
		{"Deny Existence", 0},
		{"Syncopate", 2},
		{"No More Lies", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ast, _ := c.Get(tc.name)
			if ast == nil {
				t.Fatalf("no AST for %s", tc.name)
			}
			gs := NewGameState(4, rand.New(rand.NewSource(107)), nil)
			gs.Turn, gs.Active = 5, 3
			gs.Phase, gs.Step = "main", "precombat_main"
			for i := range gs.Seats {
				gs.Seats[i].Library = []*Card{{Name: "Library Card", Owner: i}, {Name: "Library Card", Owner: i}}
			}
			victim := &Card{Name: "Victim Bear", Owner: 3, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2, CMC: 2}
			gs.Stack = append(gs.Stack, &StackItem{ID: 1, Controller: 3, Card: victim})
			spell := &Card{Name: tc.name, AST: ast, Owner: 0, Types: []string{"instant"}, CMC: 2}
			gs.Stack = append(gs.Stack, &StackItem{ID: 2, Controller: 0, Card: spell, ChosenX: tc.x, Effect: collectSpellEffect(spell)})
			DrainStack(gs)
			for _, p := range gs.Seats[3].Battlefield {
				if p.Card == victim {
					t.Fatalf("%s did not counter the spell", tc.name)
				}
			}
			if cardIn(gs.Seats[3].Graveyard, victim) {
				t.Errorf("%s: the countered card went to its owner's graveyard, want exile", tc.name)
			}
			if !cardIn(gs.Seats[3].Exile, victim) {
				t.Errorf("%s: the countered card is not in its owner's exile", tc.name)
			}
		})
	}
}

// A counter without the rider still sends the card to the graveyard.
func TestCounterExileRider_PlainCounterStillGraveyard(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(counterExileRiderRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Cancel")
	gs := NewGameState(4, rand.New(rand.NewSource(107)), nil)
	gs.Turn, gs.Active = 5, 3
	victim := &Card{Name: "Victim Bear", Owner: 3, Types: []string{"creature"}, CMC: 2}
	gs.Stack = append(gs.Stack, &StackItem{ID: 1, Controller: 3, Card: victim})
	spell := &Card{Name: "Cancel", AST: ast, Owner: 0, Types: []string{"instant"}, CMC: 3}
	gs.Stack = append(gs.Stack, &StackItem{ID: 2, Controller: 0, Card: spell, Effect: collectSpellEffect(spell)})
	DrainStack(gs)
	if !cardIn(gs.Seats[3].Graveyard, victim) {
		t.Errorf("Cancel: the countered card is not in its owner's graveyard")
	}
}

const counterExileRiderRows = `
{"name": "Dissipate", "oracle_text": "Counter target spell. If that spell is countered this way, exile it instead of putting it into its owner's graveyard.", "type_line": "Instant", "mana_cost": "{1}{U}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Dissipate", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterSpell", "kind": "counter_spell", "target": {"__ast_type__": "Filter", "base": "spell", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "unless": null}], "layer": null}, "raw": "counter target spell"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "replacement_static", "args": ["if that spell is countered this way, exile"], "layer": null}, "raw": "if that spell is countered this way, exile it instead of putting it into its owner's graveyard"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Void Shatter", "oracle_text": "Devoid (This card has no color.)\nCounter target spell. If that spell is countered this way, exile it instead of putting it into its owner's graveyard.", "type_line": "Instant", "mana_cost": "{1}{U}{U}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Void Shatter", "abilities": [{"__ast_type__": "Keyword", "name": "devoid", "args": [], "raw": "devoid"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterSpell", "kind": "counter_spell", "target": {"__ast_type__": "Filter", "base": "spell", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "unless": null}], "layer": null}, "raw": "counter target spell"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "replacement_static", "args": ["if that spell is countered this way, exile"], "layer": null}, "raw": "if that spell is countered this way, exile it instead of putting it into its owner's graveyard"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Deny Existence", "oracle_text": "Counter target creature spell. If that spell is countered this way, exile it instead of putting it into its owner's graveyard.", "type_line": "Instant", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Deny Existence", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterSpell", "kind": "counter_spell", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "unless": null}], "layer": null}, "raw": "counter target creature spell"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "replacement_static", "args": ["if that spell is countered this way, exile"], "layer": null}, "raw": "if that spell is countered this way, exile it instead of putting it into its owner's graveyard"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Syncopate", "oracle_text": "Counter target spell unless its controller pays {X}. If that spell is countered this way, exile it instead of putting it into its owner's graveyard.", "type_line": "Instant", "mana_cost": "{X}{U}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Syncopate", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterSpell", "kind": "counter_spell", "target": {"__ast_type__": "Filter", "base": "spell", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "unless": null}], "layer": null}, "raw": "counter target spell unless its controller pays {x}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "replacement_static", "args": ["if that spell is countered this way, exile"], "layer": null}, "raw": "if that spell is countered this way, exile it instead of putting it into its owner's graveyard"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "No More Lies", "oracle_text": "Counter target spell unless its controller pays {3}. If that spell is countered this way, exile it instead of putting it into its owner's graveyard.", "type_line": "Instant", "mana_cost": "{W}{U}", "cmc": 2.0, "colors": ["U", "W"], "ast": {"__ast_type__": "CardAST", "name": "No More Lies", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterSpell", "kind": "counter_spell", "target": {"__ast_type__": "Filter", "base": "spell", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "unless": null}], "layer": null}, "raw": "counter target spell unless its controller pays {3}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "replacement_static", "args": ["if that spell is countered this way, exile"], "layer": null}, "raw": "if that spell is countered this way, exile it instead of putting it into its owner's graveyard"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Cancel", "oracle_text": "Counter target spell.", "type_line": "Instant", "mana_cost": "{1}{U}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Cancel", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterSpell", "kind": "counter_spell", "target": {"__ast_type__": "Filter", "base": "spell", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "unless": null}], "layer": null}, "raw": "counter target spell"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
