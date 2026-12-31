package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "If you would draw a card except the first one you draw in each of your
// draw steps, draw two cards instead." Teferi's Ageless Insight did
// nothing, Alhammarret's Archive (registered by name) doubled the draw-step
// draw too, and Thought Reflection was a per-card registration. All three
// now come from the card's static. Rows are verbatim export entries.
const drawDoublerRows = `{"name": "Teferi's Ageless Insight", "oracle_text": "If you would draw a card except the first one you draw in each of your draw steps, draw two cards instead.", "type_line": "Legendary Enchantment", "mana_cost": "{2}{U}{U}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Teferi's Ageless Insight", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["you would draw a card except the first one you draw in each of your draw steps", "draw two cards instead"], "layer": null}, "raw": "if you would draw a card except the first one you draw in each of your draw steps, draw two cards instead"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Thought Reflection", "oracle_text": "If you would draw a card, draw two cards instead.", "type_line": "Enchantment", "mana_cost": "{4}{U}{U}{U}", "cmc": 7.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Thought Reflection", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "would_event_check", "args": ["draw_card"], "layer": null}, "draw two cards instead"], "layer": null}, "raw": "if you would draw a card, draw two cards instead"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}
{"name": "Alhammarret's Archive", "oracle_text": "If you would gain life, you gain twice that much life instead.\nIf you would draw a card except the first one you draw in each of your draw steps, draw two cards instead.", "type_line": "Legendary Artifact", "mana_cost": "{5}", "cmc": 5.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Alhammarret's Archive", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "replacement_static", "args": [{"__ast_type__": "Replacement", "kind": "replacement", "trigger_event": "gain_life", "replacement": {"__ast_type__": "GainLife", "kind": "gain_life", "amount": "x*2", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}}, "if you would gain life, you gain twice that much life instead"], "layer": null}, "raw": "if you would gain life, you gain twice that much life instead"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["you would draw a card except the first one you draw in each of your draw steps", "draw two cards instead"], "layer": null}, "raw": "if you would draw a card except the first one you draw in each of your draw steps, draw two cards instead"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func drawDoublerGame(t *testing.T, name string) *GameState {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(drawDoublerRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(121)), nil)
	gs.Active, gs.Phase, gs.Step = 1, "main", "precombat_main"
	for i := 0; i < 20; i++ {
		gs.Seats[1].Library = append(gs.Seats[1].Library, &Card{Name: "Island", Owner: 1, Types: []string{"land"}})
	}
	p := addBattlefieldWithAST(gs, 1, name, 0, 0, ast, "artifact")
	RegisterReplacementsForPermanent(gs, p)
	return gs
}

func TestDrawDoubler_AgelessInsightExceptFirstDrawStepDraw(t *testing.T) {
	gs := drawDoublerGame(t, "Teferi's Ageless Insight")
	DrawN(gs, 1, 2, nil) // Divination
	if n := len(gs.Seats[1].Hand); n != 4 {
		t.Fatalf("a spell's two draws become four, hand=%d", n)
	}
	gs.Phase, gs.Step = "beginning", "draw"
	DrawForTurn(gs, 1)
	if n := len(gs.Seats[1].Hand); n != 5 {
		t.Fatalf("the first draw of its own draw step is not doubled, hand=%d (want 5)", n)
	}
}

// Siblings (not on the benchmark): Alhammarret's Archive has the same
// exception; Thought Reflection doubles every draw.
func TestDrawDoubler_ArchiveAndThoughtReflection(t *testing.T) {
	gs := drawDoublerGame(t, "Alhammarret's Archive")
	gs.Phase, gs.Step = "beginning", "draw"
	DrawForTurn(gs, 1)
	if n := len(gs.Seats[1].Hand); n != 1 {
		t.Fatalf("Alhammarret's Archive must not double the first draw-step draw, hand=%d", n)
	}
	gs = drawDoublerGame(t, "Thought Reflection")
	gs.Phase, gs.Step = "beginning", "draw"
	DrawForTurn(gs, 1)
	if n := len(gs.Seats[1].Hand); n != 2 {
		t.Fatalf("Thought Reflection doubles every draw, hand=%d", n)
	}
}
