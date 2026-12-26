package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Whenever a creature an opponent controls enters, you may have that
// player lose 1 life" (Blood Seeker, Suture Priest). "That player" is the
// entering creature's controller. In a 4-player game it went to the
// lowest-life opponent instead, so whoever was already losing kept
// bleeding while the player who made the creature lost nothing. Rows are
// the verbatim prod ast_dataset.jsonl entries.
const oppEntersThatPlayerRows = `
{"name": "Blood Seeker", "oracle_text": "Whenever a creature an opponent controls enters, you may have that player lose 1 life.", "type_line": "Creature — Vampire Shaman", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Blood Seeker", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_creature_event", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["you may have that player lose 1 life"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature an opponent controls enters, you may have that player lose 1 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Suture Priest", "oracle_text": "Whenever another creature you control enters, you may gain 1 life.\nWhenever a creature an opponent controls enters, you may have that player lose 1 life.", "type_line": "Creature — Phyrexian Cleric", "mana_cost": "{1}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Suture Priest", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "another_typed_enters", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever another creature you control enters, you may gain 1 life"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_creature_event", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["you may have that player lose 1 life"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature an opponent controls enters, you may have that player lose 1 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func oppEntersThatPlayerGame(t *testing.T, name string) *GameState {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(oppEntersThatPlayerRows)))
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
	for _, s := range gs.Seats {
		s.Life = 40
	}
	// Seat 0 is the lowest-life opponent of the controller (seat 3).
	gs.Seats[0].Life = 30
	src := addBattlefield(gs, 3, name, 2, 2, "creature")
	src.Card.AST = ast
	return gs
}

// checkOppEntersLife: every seat at its starting life minus lost[seat].
func checkOppEntersLife(t *testing.T, gs *GameState, lost map[int]int) {
	t.Helper()
	for i, s := range gs.Seats {
		w := 40
		if i == 0 {
			w = 30
		}
		w -= lost[i]
		if s.Life != w {
			t.Fatalf("seat %d at %d life, want %d", i, s.Life, w)
		}
	}
}

func TestOppEnters4P_ThatPlayerIsTheEnteringCreaturesController(t *testing.T) {
	for _, name := range []string{"Blood Seeker", "Suture Priest"} {
		for _, entering := range []int{1, 2} {
			gs := oppEntersThatPlayerGame(t, name)
			CreateCreatureToken(gs, entering, "Goblin", []string{"creature", "goblin"}, 1, 1)
			DrainStack(gs)
			t.Run(name, func(t *testing.T) {
				checkOppEntersLife(t, gs, map[int]int{entering: 1})
			})
		}
	}
}

func TestOppEnters4P_OwnCreatureDoesNotDrainAnOpponent(t *testing.T) {
	gs := oppEntersThatPlayerGame(t, "Blood Seeker")
	CreateCreatureToken(gs, 3, "Goblin", []string{"creature", "goblin"}, 1, 1)
	DrainStack(gs)
	checkOppEntersLife(t, gs, nil)
}
