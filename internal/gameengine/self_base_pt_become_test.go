package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r11 g1001 #387/#581/#785: Moon Girl and Devil Dinosaur's "Whenever
// you draw your second card each turn, until end of turn, Moon Girl and
// Devil Dinosaur's base power and toughness become 6/6 and they gain
// trample" resolved with trigger_fragment resolved=false; the creature
// never became 6/6. Row is the verbatim prod entry.
const moonGirlRow = `{"name": "Moon Girl and Devil Dinosaur", "oracle_text": "Whenever you draw your second card each turn, until end of turn, Moon Girl and Devil Dinosaur's base power and toughness become 6/6 and they gain trample.\nWhenever an artifact you control enters, draw a card. This ability triggers only once each turn.", "type_line": "Legendary Creature — Human Dinosaur Hero", "mana_cost": "{1}{G}{U}", "cmc": 3.0, "colors": ["G", "U"], "ast": {"__ast_type__": "CardAST", "name": "Moon Girl and Devil Dinosaur", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "you_whenever", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "ordinal_trigger_tail", "args": ["your second card each turn, until end of turn, ~'s base power and toughness become 6/6 and they gain trample"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you draw your second card each turn, until end of turn, ~'s base power and toughness become 6/6 and they gain trample"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "artifact_you_control_enters", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": "once_per_turn", "raw": "whenever an artifact you control enters, draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestSelfBasePTBecome_MoonGirlSecondDraw(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(moonGirlRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Moon Girl and Devil Dinosaur")
	if !ok {
		t.Fatal("no Moon Girl and Devil Dinosaur row")
	}
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 17, 0, "main", "precombat_main"
	mg := addBattlefield(gs, 0, "Moon Girl and Devil Dinosaur", 1, 3, "legendary", "creature", "human", "dinosaur")
	mg.Card.AST = ast
	var eff gameast.Effect
	for _, ab := range ast.Abilities {
		if tr, ok := ab.(*gameast.Triggered); ok && strings.Contains(tr.Raw, "second card") {
			eff = tr.Effect
		}
	}
	if eff == nil {
		t.Fatal("no second-draw trigger")
	}
	ResolveEffect(gs, mg, eff)
	if p, tg := gs.PowerOf(mg), gs.ToughnessOf(mg); p != 6 || tg != 6 {
		t.Fatalf("Moon Girl is %d/%d after its second-draw trigger, want 6/6", p, tg)
	}
	if !gs.HasKeywordOf(mg, "trample") {
		t.Fatal("Moon Girl did not gain trample")
	}
}
