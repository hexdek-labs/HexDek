package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Counter target spell with mana value N or less / greater" (astload
// counter_spell_mana_value.go + matchesCounterFilter). Verbatim prod
// ast_dataset.jsonl rows; 4 seats, the targeted creature spell belongs to
// seat 2, the counterspell to seat 0.

func counterMVRun(t *testing.T, name, victimCost string, victimMV, x int) (*GameState, *Card) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(counterSpellMVRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get(name)
	if ast == nil {
		t.Fatalf("no AST for %s", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(36)), nil)
	gs.Turn, gs.Active = 5, 2
	gs.Phase, gs.Step = "main", "precombat_main"
	victim := &Card{Name: "Victim Beast", Owner: 2, Types: []string{"creature"}, BasePower: 3, BaseToughness: 3,
		CMC: victimMV, ManaCostString: victimCost}
	gs.Stack = append(gs.Stack, &StackItem{ID: 1, Controller: 2, Card: victim, ChosenX: x})
	spell := &Card{Name: name, AST: ast, Owner: 0, Types: []string{"instant"}, CMC: 2}
	gs.Stack = append(gs.Stack, &StackItem{ID: 2, Controller: 0, Card: spell, Effect: collectSpellEffect(spell)})
	DrainStack(gs)
	return gs, victim
}

func TestCounterSpellManaValue_OnlyCountersInRange(t *testing.T) {
	for _, tc := range []struct {
		name    string
		in, out int // a mana value the rider allows / forbids
	}{
		{"Disdainful Stroke", 4, 3},
		{"Minor Misstep", 1, 2},
		{"Liquify", 3, 4},
		{"Thoughtbind", 4, 5},
		{"Horribly Awry", 4, 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gs, v := counterMVRun(t, tc.name, "", tc.in, 0)
			if victimResolved(gs, v) {
				t.Errorf("a mana value %d spell was not countered", tc.in)
			}
			gs, v = counterMVRun(t, tc.name, "", tc.out, 0)
			if !victimResolved(gs, v) {
				t.Errorf("a mana value %d spell was countered; the rider forbids it", tc.out)
			}
		})
	}
}

// X counts on the stack (CR 202.3e): an {X}{G} spell cast with X=3 has
// mana value 4, so Disdainful Stroke counters it and Thoughtbind can't.
func TestCounterSpellManaValue_XOnTheStack(t *testing.T) {
	gs, v := counterMVRun(t, "Disdainful Stroke", "{X}{G}", 1, 3)
	if victimResolved(gs, v) {
		t.Errorf("Disdainful Stroke did not counter an X=3 {X}{G} spell (mana value 4)")
	}
	gs, v = counterMVRun(t, "Thoughtbind", "{X}{G}", 1, 4)
	if !victimResolved(gs, v) {
		t.Errorf("Thoughtbind countered an X=4 {X}{G} spell (mana value 5)")
	}
}

const counterSpellMVRows = `
{"name": "Disdainful Stroke", "oracle_text": "Counter target spell with mana value 4 or greater.", "type_line": "Instant", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Disdainful Stroke", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterSpell", "kind": "counter_spell", "target": {"__ast_type__": "Filter", "base": "spell", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "unless": null}], "layer": null}, "raw": "counter target spell with mana value 4 or greater"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Minor Misstep", "oracle_text": "Counter target spell with mana value 1 or less.", "type_line": "Instant", "mana_cost": "{U}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Minor Misstep", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterSpell", "kind": "counter_spell", "target": {"__ast_type__": "Filter", "base": "spell", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "unless": null}], "layer": null}, "raw": "counter target spell with mana value 1 or less"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Liquify", "oracle_text": "Counter target spell with mana value 3 or less. If that spell is countered this way, exile it instead of putting it into its owner's graveyard.", "type_line": "Instant", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Liquify", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterSpell", "kind": "counter_spell", "target": {"__ast_type__": "Filter", "base": "spell", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "unless": null}], "layer": null}, "raw": "counter target spell with mana value 3 or less"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "replacement_static", "args": ["if that spell is countered this way, exile"], "layer": null}, "raw": "if that spell is countered this way, exile it instead of putting it into its owner's graveyard"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Thoughtbind", "oracle_text": "Counter target spell with mana value 4 or less.", "type_line": "Instant", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Thoughtbind", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterSpell", "kind": "counter_spell", "target": {"__ast_type__": "Filter", "base": "spell", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "unless": null}], "layer": null}, "raw": "counter target spell with mana value 4 or less"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Horribly Awry", "oracle_text": "Devoid (This card has no color.)\nCounter target creature spell with mana value 4 or less. If that spell is countered this way, exile it instead of putting it into its owner's graveyard.", "type_line": "Instant", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Horribly Awry", "abilities": [{"__ast_type__": "Keyword", "name": "devoid", "args": [], "raw": "devoid"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterSpell", "kind": "counter_spell", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "unless": null}], "layer": null}, "raw": "counter target creature spell with mana value 4 or less"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "replacement_static", "args": ["if that spell is countered this way, exile"], "layer": null}, "raw": "if that spell is countered this way, exile it instead of putting it into its owner's graveyard"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
