package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r7 g604: Genesis ("At the beginning of your upkeep, if this
// creature is in your graveyard, you may pay {2}{G} ...") put its upkeep
// trigger on the stack while it was on the battlefield. The graveyard-only
// text check knew "this card is in your graveyard" but not the current
// "this creature" templating. Row generated with
// scripts/export_ast_dataset.py from hexdek.dev oracle text.
const genesisRow = `{"name": "Genesis", "oracle_text": "At the beginning of your upkeep, if this creature is in your graveyard, you may pay {2}{G}. If you do, return target creature card from your graveyard to your hand.", "type_line": "Creature \u2014 Incarnation", "mana_cost": "{4}{G}", "cmc": 5, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Genesis", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Modification", "kind": "conditional_effect", "args": ["if this creature is in your graveyard, you may pay {2}{g}"], "layer": null}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "did_prior_action", "args": []}, "body": {"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "owners_hand"}, "else_body": null}]}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, if this creature is in your graveyard, you may pay {2}{g}. if you do, return target creature card from your graveyard to your hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestGenesis_NoUpkeepTriggerOnTheBattlefield(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(genesisRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Genesis")
	if !ok {
		t.Fatal("no AST row for Genesis")
	}
	gs := NewGameState(2, rand.New(rand.NewSource(9)), nil)
	gs.Turn, gs.Active = 6, 0
	p := addCreature(gs, 0, "Genesis", 4, 4)
	p.Card.AST = ast
	gs.Phase, gs.Step = "beginning", "upkeep"
	FirePhaseTriggers(gs, "beginning", "upkeep")
	DrainStack(gs)
	if n := stackPushesFrom(gs, "Genesis"); n != 0 {
		t.Fatalf("Genesis put %d abilities on the stack from the battlefield, want 0 (it works only from the graveyard)", n)
	}
}

func TestTriggerFunctionsFromGraveyard_ThisCreatureTemplating(t *testing.T) {
	for _, raw := range []string{
		"at the beginning of your upkeep, if this creature is in your graveyard, you may pay {2}{g}",
		"at the beginning of your upkeep, if ~ is in your graveyard, you may pay {2}{g}",
		"at the beginning of your upkeep, if this card is in your graveyard, return it",
	} {
		if !triggerFunctionsFromGraveyard(raw) {
			t.Errorf("not recognised as graveyard-only: %q", raw)
		}
	}
	if triggerFunctionsFromGraveyard("at the beginning of your upkeep, if a creature card is in your graveyard, draw a card") {
		t.Error("a trigger about another card in the graveyard is not graveyard-only")
	}
}
