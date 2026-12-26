package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Whenever a player casts a spell, ... that player draws a card"
// (Glademuse), "whenever an opponent casts a spell, that player draws
// seven cards" (Forced Fruition) and "whenever an opponent draws a card,
// that player loses 1 life" (Scrawling Crawler) mean the caster / drawer.
// The cast and draw dispatchers never recorded who that was, so in a
// 4-player game "that player" fell back to the first opponent (Glademuse,
// Forced Fruition) or the controller (Scrawling Crawler). Rows are the
// verbatim prod ast_dataset.jsonl entries.
const castDrawThatPlayerRows = `
{"name": "Glademuse", "oracle_text": "Whenever a player casts a spell, if it's not their turn, that player draws a card.", "type_line": "Creature — Beast", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Glademuse", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "any_player_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["it's not their turn"]}, "body": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "that_player", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a player casts a spell, if it's not their turn, that player draws a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Scrawling Crawler", "oracle_text": "At the beginning of your upkeep, each player draws a card.\nWhenever an opponent draws a card, that player loses 1 life.", "type_line": "Artifact Creature — Phyrexian Construct", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Scrawling Crawler", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, each player draws a card"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_draw_card", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["that"]}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an opponent draws a card, that player loses 1 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Forced Fruition", "oracle_text": "Whenever an opponent casts a spell, that player draws seven cards.", "type_line": "Enchantment", "mana_cost": "{4}{U}{U}", "cmc": 6.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Forced Fruition", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 7, "target": {"__ast_type__": "Filter", "base": "that_player", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an opponent casts a spell, that player draws seven cards"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func castDrawThatPlayerGame(t *testing.T, name string) *GameState {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(castDrawThatPlayerRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active = 5, 1
	gs.Phase, gs.Step = "main", "precombat_main"
	for i, s := range gs.Seats {
		s.Life = 40
		for j := 0; j < 10; j++ {
			addLibrary(gs, i, "Island")
		}
	}
	src := addBattlefield(gs, 3, name, 2, 2, "creature")
	src.Card.AST = ast
	return gs
}

func handSizes(gs *GameState) []int {
	out := make([]int, len(gs.Seats))
	for i, s := range gs.Seats {
		out[i] = len(s.Hand)
	}
	return out
}

func checkDrew(t *testing.T, gs *GameState, before []int, drew map[int]int) {
	t.Helper()
	for i, s := range gs.Seats {
		if got := len(s.Hand) - before[i]; got != drew[i] {
			t.Fatalf("seat %d drew %d cards, want %d", i, got, drew[i])
		}
	}
}

func TestCastTrigger4P_GlademuseCasterDraws(t *testing.T) {
	gs := castDrawThatPlayerGame(t, "Glademuse")
	before := handSizes(gs)
	FireCastTriggers(gs, 2, &Card{Name: "Shock", Owner: 2, Types: []string{"instant"}, CMC: 1})
	DrainStack(gs)
	checkDrew(t, gs, before, map[int]int{2: 1})
}

func TestCastTrigger4P_ForcedFruitionCasterDrawsSeven(t *testing.T) {
	gs := castDrawThatPlayerGame(t, "Forced Fruition")
	before := handSizes(gs)
	FireCastTriggers(gs, 2, &Card{Name: "Shock", Owner: 2, Types: []string{"instant"}, CMC: 1})
	DrainStack(gs)
	checkDrew(t, gs, before, map[int]int{2: 7})
}

func TestDrawTrigger4P_ScrawlingCrawlerDrawerLosesLife(t *testing.T) {
	gs := castDrawThatPlayerGame(t, "Scrawling Crawler")
	DrawCards(gs, 2, 1, nil)
	DrainStack(gs)
	for i, s := range gs.Seats {
		want := 40
		if i == 2 {
			want = 39
		}
		if s.Life != want {
			t.Fatalf("seat %d at %d life, want %d (seat 2 drew)", i, s.Life, want)
		}
	}
}
