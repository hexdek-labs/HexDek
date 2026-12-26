package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Wartime Protestors: "Whenever another Ally you control enters, put a
// +1/+1 counter on that creature and it gains haste until end of turn."
// The counter's subject parses as bare "that". Row is verbatim prod
// ast_dataset.jsonl.

func TestWartimeProtestors_CounterOnTheEnteringAlly(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(wartimeProtestorsRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Wartime Protestors")
	gs := NewGameState(4, rand.New(rand.NewSource(27)), nil)
	gs.Active, gs.Phase, gs.Step = 1, "main", "precombat_main"
	wp := subjectEnter(gs, 1, &Card{Name: "Wartime Protestors", AST: ast, Types: []string{"creature", "human", "rebel", "ally"},
		TypeLine: "Creature — Human Rebel Ally", BasePower: 3, BaseToughness: 2})
	ally := subjectEnter(gs, 1, &Card{Name: "Test Ally", Types: []string{"creature", "ally"},
		TypeLine: "Creature — Ally", BasePower: 1, BaseToughness: 1})
	if wp.Counters["+1/+1"] != 0 {
		t.Errorf("Wartime Protestors put the counter on itself (%d)", wp.Counters["+1/+1"])
	}
	if ally.Counters["+1/+1"] != 1 {
		t.Errorf("entering Ally has %d +1/+1 counters, want 1", ally.Counters["+1/+1"])
	}
}

const wartimeProtestorsRow = `
{"name": "Wartime Protestors", "oracle_text": "Haste\nWhenever another Ally you control enters, put a +1/+1 counter on that creature and it gains haste until end of turn.", "type_line": "Creature — Human Rebel Ally", "mana_cost": "{3}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Wartime Protestors", "abilities": [{"__ast_type__": "Keyword", "name": "haste", "args": [], "raw": "haste"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "another_typed_enters", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "that", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "haste", "target": {"__ast_type__": "Filter", "base": "that_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever another ally you control enters, put a +1/+1 counter on that creature and it gains haste until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
