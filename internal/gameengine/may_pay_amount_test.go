package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// may_pay_amount ("you may pay {X}. When you do, …X…") had no resolve
// case (Wildborn Preserver 8,550 live gap obs …). Verbatim prod row.
const wildbornRow = `
{"name": "Wildborn Preserver", "oracle_text": "Flash (You may cast this spell any time you could cast an instant.)\nReach (This creature can block creatures with flying.)\nWhenever another non-Human creature you control enters, you may pay {X}. When you do, put X +1/+1 counters on this creature.", "type_line": "Creature — Elf Archer", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Wildborn Preserver", "abilities": [{"__ast_type__": "Keyword", "name": "flash", "args": [], "raw": "flash"}, {"__ast_type__": "Keyword", "name": "reach", "args": [], "raw": "reach"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "another_typed_enters", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "may_pay_amount", "args": ["x"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever another non-human creature you control enters, you may pay {x}"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "when_you_do", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": "x", "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when you do, put x +1/+1 counters on this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestMayPayAmount_WildbornPreserverGrowsByX(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(wildbornRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Wildborn Preserver")
	gs := newFixtureGame(t)
	wp := addBattlefieldWithAST(gs, 0, "Wildborn Preserver", 2, 2, ast, "creature", "elf", "archer")
	gs.Seats[0].ManaPool = 3
	var trig *gameast.Triggered
	for _, ab := range ast.Abilities {
		if tr, ok := ab.(*gameast.Triggered); ok && tr.Trigger.Event != "when_you_do" {
			trig = tr
		}
	}
	PushTriggeredAbilityNode(gs, wp, trig)
	DrainStack(gs)
	if got := wp.Counters["+1/+1"]; got != 3 {
		t.Errorf("paying X=3 should put three +1/+1 counters on Wildborn Preserver, got %d", got)
	}
	if gs.Seats[0].ManaPool != 0 {
		t.Errorf("X should be paid; pool = %d", gs.Seats[0].ManaPool)
	}
	if n := wp.Flags["parser_gap"]; n != 0 {
		t.Errorf("parser_gap flag = %d, want 0", n)
	}
}

func TestMayPayAmount_KeepsManaForTheNextSpell(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(wildbornRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Wildborn Preserver")
	gs := newFixtureGame(t)
	wp := addBattlefieldWithAST(gs, 0, "Wildborn Preserver", 2, 2, ast, "creature", "elf", "archer")
	gs.Seats[0].ManaPool = 5
	gs.Seats[0].Hand = []*Card{{Name: "Two Drop", Owner: 0, Types: []string{"creature"}, CMC: 2, ManaCostString: "{1}{G}"}}
	for _, ab := range ast.Abilities {
		if tr, ok := ab.(*gameast.Triggered); ok && tr.Trigger.Event != "when_you_do" {
			PushTriggeredAbilityNode(gs, wp, tr)
		}
	}
	DrainStack(gs)
	if got := wp.Counters["+1/+1"]; got != 3 {
		t.Errorf("with a 2-drop in hand X should be 5-2=3, got %d counters", got)
	}
	if gs.Seats[0].ManaPool != 2 {
		t.Errorf("2 mana should be kept for the 2-drop; pool = %d", gs.Seats[0].ManaPool)
	}
}
