package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r4 g306: the Ring tempted the Nazgûl player at least seven times
// and no Wraith ever got a counter ("Whenever the Ring tempts you, put a
// +1/+1 counter on each Wraith you control"). Row is the verbatim prod
// ast_dataset.jsonl entry.
const nazgulRow = `
{"name": "Nazgûl", "oracle_text": "Deathtouch\nWhen this creature enters, the Ring tempts you.\nWhenever the Ring tempts you, put a +1/+1 counter on each Wraith you control.\nA deck can have up to nine cards named Nazgûl.", "type_line": "Creature — Wraith Knight", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Nazgûl", "abilities": [{"__ast_type__": "Keyword", "name": "deathtouch", "args": [], "raw": "deathtouch"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "ring_tempts_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, the ring tempts you"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "ring_tempts_you", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "wraith", "quantifier": "each", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever the ring tempts you, put a +1/+1 counter on each wraith you control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "deck_can_have_up_to", "args": ["nine"], "layer": null}, "raw": "a deck can have up to nine cards named ~"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestNazgul_RingTemptsCountersEachWraith(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(nazgulRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Nazgûl")
	if !ok {
		t.Fatal("no AST row")
	}
	gs := NewGameState(2, rand.New(rand.NewSource(18)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	var wraiths []*Permanent
	for i := 0; i < 2; i++ {
		n := addCreature(gs, 0, "Nazgûl", 1, 2)
		n.Card.Types = []string{"creature", "wraith", "knight"}
		n.Card.AST = ast
		wraiths = append(wraiths, n)
	}
	other := addCreature(gs, 0, "Grizzly Bears", 2, 2)
	theirs := addCreature(gs, 1, "Opp Wraith", 1, 1)
	theirs.Card.Types = []string{"creature", "wraith"}

	TheRingTemptsYou(gs, 0)
	DrainStack(gs)
	// Two Nazgûl each trigger once: each Wraith you control gets two counters.
	for _, w := range wraiths {
		if got := w.Counters["+1/+1"]; got != 2 {
			t.Fatalf("Nazgûl has %d +1/+1 counters after one temptation with two Nazgûl, want 2", got)
		}
	}
	if other.Counters["+1/+1"] != 0 || theirs.Counters["+1/+1"] != 0 {
		t.Fatal("a non-Wraith or an opponent's Wraith got a counter")
	}
	TheRingTemptsYou(gs, 1)
	DrainStack(gs)
	if got := wraiths[0].Counters["+1/+1"]; got != 2 {
		t.Fatalf("the opponent being tempted triggered Nazgûl (%d counters)", got)
	}
}
