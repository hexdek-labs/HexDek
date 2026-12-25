package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r4 (g302, g305): Riders of the Mark's "At the beginning of your end
// step, if this creature attacked this turn, return it to its owner's
// hand. If you do, create a number of 1/1 white Human Soldier creature
// tokens equal to its toughness." never happened: the gate "this creature
// attacked this turn" came back condition_unrecognized. Row is the
// verbatim prod ast_dataset.jsonl entry.
const ridersRows = `
{"name": "Riders of the Mark", "oracle_text": "Affinity for Humans (This spell costs {1} less to cast for each Human you control.)\nTrample, haste\nAt the beginning of your end step, if this creature attacked this turn, return it to its owner's hand. If you do, create a number of 1/1 white Human Soldier creature tokens equal to its toughness.", "type_line": "Creature — Human Knight", "mana_cost": "{6}{R}", "cmc": 7.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Riders of the Mark", "abilities": [{"__ast_type__": "Keyword", "name": "affinity for humans", "args": [], "raw": "affinity for humans"}, {"__ast_type__": "Keyword", "name": "trample", "args": [], "raw": "trample"}, {"__ast_type__": "Keyword", "name": "haste", "args": [], "raw": "haste"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["this creature attacked this turn"]}, "body": {"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "that_thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "owners_hand"}, "else_body": null}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "did_prior_action", "args": []}, "body": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["create a number of 1/1 white human soldier creature tokens equal to its toughness"], "layer": null}, "else_body": null}]}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your end step, if this creature attacked this turn, return it to its owner's hand. if you do, create a number of 1/1 white human soldier creature tokens equal to its toughness"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func ridersGame(t *testing.T) (*GameState, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(ridersRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Riders of the Mark")
	if !ok {
		t.Fatal("no AST row")
	}
	gs := NewGameState(2, rand.New(rand.NewSource(5)), nil)
	gs.Turn, gs.Active = 4, 0
	riders := addCreature(gs, 0, "Riders of the Mark", 7, 4)
	riders.Card.Types = []string{"creature", "human", "knight"}
	riders.Card.AST = ast
	return gs, riders
}

func ridersSoldiers(gs *GameState) int {
	n := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() {
			n++
		}
	}
	return n
}

func TestRidersOfTheMark_AttackedReturnsAndMakesSoldiers(t *testing.T) {
	gs, riders := ridersGame(t)
	markAttackedThisTurn(gs, riders)
	gs.Phase, gs.Step = "ending", "end"
	FirePhaseTriggers(gs, "ending", "end")
	DrainStack(gs)
	for _, p := range gs.Seats[0].Battlefield {
		if p == riders {
			t.Fatal("Riders of the Mark still on the battlefield after attacking")
		}
	}
	inHand := false
	for _, c := range gs.Seats[0].Hand {
		if c == riders.Card {
			inHand = true
		}
	}
	if !inHand {
		t.Fatal("Riders of the Mark not returned to its owner's hand")
	}
	if got := ridersSoldiers(gs); got != 4 {
		t.Fatalf("%d Soldier tokens, want 4 (its toughness)", got)
	}
}

func TestRidersOfTheMark_DidNotAttackStays(t *testing.T) {
	gs, riders := ridersGame(t)
	gs.Phase, gs.Step = "ending", "end"
	FirePhaseTriggers(gs, "ending", "end")
	DrainStack(gs)
	found := false
	for _, p := range gs.Seats[0].Battlefield {
		if p == riders {
			found = true
		}
	}
	if !found {
		t.Fatal("Riders of the Mark left the battlefield without attacking")
	}
	if got := ridersSoldiers(gs); got != 0 {
		t.Fatalf("%d Soldier tokens without attacking, want 0", got)
	}
}
