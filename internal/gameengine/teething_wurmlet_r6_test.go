package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r6 g501 #1151/#1319/#1425: Teething Wurmlet gained life on each
// trigger but never got "If this is the first time this ability has
// resolved this turn, put a +1/+1 counter on this creature" — the exporter
// split that sentence into its own static ability, which never resolves.
// Row as exported by scripts/export_ast_dataset.py.
const teethingWurmletRow = `{"name": "Teething Wurmlet", "oracle_text": "This creature has deathtouch as long as you control three or more artifacts.\nWhenever an artifact you control enters, you gain 1 life. If this is the first time this ability has resolved this turn, put a +1/+1 counter on this creature.", "type_line": "Creature \u2014 Wurm", "ast": {"__ast_type__": "CardAST", "name": "Teething Wurmlet", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["this creature has deathtouch as long as you control three or more artifacts"], "layer": null}, "raw": "this creature has deathtouch as long as you control three or more artifacts"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "artifact_you_control_enters", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an artifact you control enters, you gain 1 life"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["this is the first time this ability has resolved this turn", "put a +1/+1 counter on this creature"], "layer": null}, "raw": "if this is the first time this ability has resolved this turn, put a +1/+1 counter on this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestTeethingWurmlet_FirstResolutionEachTurnAddsACounter(t *testing.T) {
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	corpus, err := astload.LoadReader(strings.NewReader(teethingWurmletRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Teething Wurmlet")
	if !ok {
		t.Fatal("row not loaded")
	}
	w := addBattlefield(gs, 0, "Teething Wurmlet", 1, 1, "creature", "phyrexian", "wurm")
	w.Card.AST = ast
	life := gs.Seats[0].Life
	enterArtifact := func(name string) {
		a := addBattlefield(gs, 0, name, 0, 0, "artifact")
		FirePermanentETBTriggers(gs, a)
		DrainStack(gs)
	}
	enterArtifact("Relic A")
	enterArtifact("Relic B")
	if got := gs.Seats[0].Life - life; got != 2 {
		t.Fatalf("gained %d life from two artifacts, want 2", got)
	}
	if got := w.Counters["+1/+1"]; got != 1 {
		t.Fatalf("%d +1/+1 counters after two resolutions in one turn, want 1", got)
	}
	gs.Turn++
	enterArtifact("Relic C")
	if got := w.Counters["+1/+1"]; got != 2 {
		t.Fatalf("%d +1/+1 counters after the first resolution of the next turn, want 2", got)
	}
}
