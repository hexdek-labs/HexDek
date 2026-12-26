package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r13 g1203 #533: Perplex ("Counter target spell unless its controller
// discards their hand") countered Blasphemous Act outright; the discard was
// never offered. Verbatim prod row.
const perplexUnlessRow = `{"name": "Perplex", "oracle_text": "Counter target spell unless its controller discards their hand.\nTransmute {1}{U}{B} ({1}{U}{B}, Discard this card: Search your library for a card with the same mana value as this card, reveal it, put it into your hand, then shuffle. Transmute only as a sorcery.)", "type_line": "Instant", "mana_cost": "{1}{U}{B}", "cmc": 3.0, "colors": ["B", "U"], "ast": {"__ast_type__": "CardAST", "name": "Perplex", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterSpell", "kind": "counter_spell", "target": {"__ast_type__": "Filter", "base": "spell", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "unless": null}], "layer": null}, "raw": "counter target spell unless its controller discards their hand"}, {"__ast_type__": "Keyword", "name": "transmute", "args": ["{1}{u}{b}"], "raw": "transmute {1}{u}{b}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

// perplexVersus casts Perplex (seat 0) at a 4-mana sorcery seat 2 controls
// while seat 2 holds handSize cards; returns the target and seat 2.
func perplexVersus(t *testing.T, handSize int) (*GameState, *StackItem) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(perplexUnlessRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Perplex")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 21, 2, "main", "precombat_main"
	for i := 0; i < handSize; i++ {
		gs.Seats[2].Hand = append(gs.Seats[2].Hand, &Card{Name: "Held Card", Owner: 2, Types: []string{"sorcery"}, CMC: 2})
	}
	target := &StackItem{Controller: 2, Kind: "spell", Card: &Card{Name: "Blasphemous Act", Owner: 2, Types: []string{"sorcery"}, CMC: 4}}
	gs.Stack = append(gs.Stack, target)
	px := &Card{Name: "Perplex", Owner: 0, Types: []string{"instant"}, AST: ast, CMC: 3, ManaCostString: "{1}{U}{B}"}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, px)
	AddMana(gs, gs.Seats[0], "U", 1, "test")
	AddMana(gs, gs.Seats[0], "B", 1, "test")
	AddMana(gs, gs.Seats[0], "C", 1, "test")
	if err := CastSpell(gs, 0, px, nil); err != nil {
		t.Fatal(err)
	}
	ResolveStackTop(gs) // Perplex only; the target stays on the stack
	return gs, target
}

func TestPerplexUnless_SmallHandDiscardsAndSpellSurvives(t *testing.T) {
	gs, target := perplexVersus(t, 2)
	if target.Countered {
		t.Fatal("Perplex countered the spell; its controller (2 cards, a 4-mana spell) should have discarded their hand instead")
	}
	if n := len(gs.Seats[2].Hand); n != 0 {
		t.Fatalf("seat 2 kept %d cards after choosing to discard its hand", n)
	}
}

func TestPerplexUnless_BigHandKeepsHandSpellCountered(t *testing.T) {
	gs, target := perplexVersus(t, 7)
	if !target.Countered {
		t.Fatal("seat 2 discarded 7 cards to save a 4-mana spell")
	}
	if n := len(gs.Seats[2].Hand); n != 7 {
		t.Fatalf("seat 2 hand is %d, want 7", n)
	}
}
