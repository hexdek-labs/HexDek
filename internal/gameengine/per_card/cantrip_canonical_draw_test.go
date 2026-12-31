package per_card

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// The cantrip handlers (Brainstorm, Ponder, Preordain, Gitaxian Probe, Opt,
// Consider) moved the top card by hand instead of drawing, so a draw
// replacement (Laboratory Maniac winning from an empty library), draw
// triggers and the draw count never saw the draw. Rows are verbatim; four
// seats; registry loaded.
const cantripDrawRows = `{"name": "Ponder", "oracle_text": "Look at the top three cards of your library, then put them back in any order. You may shuffle.\nDraw a card.", "type_line": "Sorcery", "mana_cost": "{U}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Ponder", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "LookAt", "kind": "look_at", "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "zone": "library_top_n", "count": 1}], "layer": null}, "raw": "look at the top three cards of your library, then put them back in any order"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Shuffle", "kind": "shuffle", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}}], "layer": null}, "raw": "you may shuffle"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Laboratory Maniac", "oracle_text": "If you would draw a card while your library has no cards in it, you win the game instead.", "type_line": "Creature — Human Wizard", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Laboratory Maniac", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "would_event_check", "args": ["draw_card"], "layer": null}, "you win the game instead"], "layer": null}, "raw": "if you would draw a card while your library has no cards in it, you win the game instead"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Opt", "oracle_text": "Scry 1. (Look at the top card of your library. You may put that card on the bottom.)\nDraw a card.", "type_line": "Instant", "mana_cost": "{U}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Opt", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Scry", "kind": "scry", "count": 1}], "layer": null}, "raw": "scry 1"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func cantripWithLabMan(t *testing.T, spell string) *gameengine.GameState {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(cantripDrawRows))
	if err != nil {
		t.Fatal(err)
	}
	get := func(n string) *gameengine.Card {
		a, ok := corpus.Get(n)
		if !ok {
			t.Fatalf("fixture missing %q", n)
		}
		return &gameengine.Card{Name: n, Owner: 2, AST: a}
	}
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(2025)), nil)
	gs.Active, gs.Phase, gs.Step = 2, "main", "precombat_main"
	for i := range gs.Seats {
		if i != 2 {
			gs.Seats[i].Library = append(gs.Seats[i].Library, &gameengine.Card{Name: "Wastes", Owner: i, Types: []string{"basic", "land"}})
		}
	}
	lm := get("Laboratory Maniac")
	lm.Types = []string{"creature", "human", "wizard"}
	p := &gameengine.Permanent{Card: lm, Controller: 2, Owner: 2, Timestamp: gs.NextTimestamp(), Flags: map[string]int{}, Counters: map[string]int{}}
	gs.Seats[2].Battlefield = append(gs.Seats[2].Battlefield, p)
	gameengine.RegisterReplacementsForPermanent(gs, p)
	c := get(spell)
	c.Types = []string{"sorcery"}
	gameengine.PushStackItem(gs, &gameengine.StackItem{Kind: "spell", Card: c, Controller: 2, Effect: gameengine.CollectSpellEffectOf(c)})
	gameengine.ResolveStackTop(gs)
	gameengine.StateBasedActions(gs)
	return gs
}

func TestCantripDraw_PonderWithLabManiacWins(t *testing.T) {
	gs := cantripWithLabMan(t, "Ponder")
	if !gs.Seats[2].Won || gs.Seats[2].Lost {
		t.Fatalf("Ponder's draw from an empty library is replaced: seat 2 wins (won=%v lost=%v)", gs.Seats[2].Won, gs.Seats[2].Lost)
	}
}

// Sibling (not on the benchmark): Opt.
func TestCantripDraw_OptWithLabManiacWins(t *testing.T) {
	gs := cantripWithLabMan(t, "Opt")
	if !gs.Seats[2].Won || gs.Seats[2].Lost {
		t.Fatalf("Opt's draw is replaced by Laboratory Maniac: seat 2 wins (won=%v lost=%v)", gs.Seats[2].Won, gs.Seats[2].Lost)
	}
}
