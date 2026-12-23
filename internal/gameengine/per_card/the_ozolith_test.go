package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// The Ozolith, verbatim prod ast_dataset.jsonl row (export 2026-10-16).
const ozolithRow = `
{"name": "The Ozolith", "oracle_text": "Whenever a creature you control leaves the battlefield, if it had counters on it, put those counters on The Ozolith.\nAt the beginning of combat on your turn, if The Ozolith has counters on it, you may move all counters from The Ozolith onto target creature.", "type_line": "Legendary Artifact", "mana_cost": "{1}", "cmc": 1.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "The Ozolith", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "ally_leaves", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["it had counters on it"]}, "body": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "those", "target": {"__ast_type__": "Filter", "base": "thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature you control leaves the battlefield, if it had counters on it, put those counters on ~"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "combat_start_yours", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "conditional_effect", "args": ["if ~ has counters on it, you may move all counters from ~ onto target creature"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of combat on your turn, if ~ has counters on it, you may move all counters from ~ onto target creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func ozolithGame(t *testing.T) (*gameengine.GameState, *gameengine.Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(ozolithRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("The Ozolith")
	gs := newGame(t, 2)
	card := &gameengine.Card{Name: "The Ozolith", AST: ast, Types: []string{"legendary", "artifact"}, Owner: 0, CMC: 1}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	gs.Seats[0].ManaPool = 5
	if err := gameengine.CastSpell(gs, 0, card, nil); err != nil {
		t.Fatal(err)
	}
	gameengine.DrainStack(gs)
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == card {
			return gs, p
		}
	}
	t.Fatal("The Ozolith not on the battlefield")
	return nil, nil
}

func TestOzolith_CollectsCountersFromCreatureThatLeaves(t *testing.T) {
	gs, oz := ozolithGame(t)
	bear := addPerm(gs, 0, "Grizzly Bears", "creature")
	bear.Card.BasePower, bear.Card.BaseToughness = 2, 2
	bear.Counters["+1/+1"] = 3
	bear.Counters["flying"] = 1
	oppBear := addPerm(gs, 1, "Opp Bears", "creature")
	oppBear.Card.BasePower, oppBear.Card.BaseToughness = 2, 2
	oppBear.Counters["+1/+1"] = 5

	gameengine.DestroyPermanent(gs, bear, nil)
	gameengine.DestroyPermanent(gs, oppBear, nil)
	gameengine.DrainStack(gs)

	if oz.Counters["+1/+1"] != 3 || oz.Counters["flying"] != 1 {
		t.Errorf("Ozolith counters = %v, want +1/+1:3 flying:1 (only the creature YOU control)", oz.Counters)
	}
}

func TestOzolith_MovesCountersAtBeginningOfCombat(t *testing.T) {
	gs, oz := ozolithGame(t)
	oz.Counters["+1/+1"] = 3
	attacker := addPerm(gs, 0, "Grizzly Bears", "creature")
	attacker.Card.BasePower, attacker.Card.BaseToughness = 2, 2
	gs.Active = 0
	gameengine.CombatPhase(gs)
	gameengine.DrainStack(gs)

	if n := oz.Counters["+1/+1"]; n != 0 {
		t.Errorf("Ozolith still has %d +1/+1 counters after its combat trigger", n)
	}
	if n := attacker.Counters["+1/+1"]; n != 3 {
		t.Errorf("creature got %d +1/+1 counters, want 3", n)
	}
	if n := oz.Flags["parser_gap"]; n != 0 {
		t.Errorf("Ozolith parser_gap flag = %d, want 0", n)
	}
}

func TestOzolith_NoCountersNoMove(t *testing.T) {
	gs, oz := ozolithGame(t)
	attacker := addPerm(gs, 0, "Grizzly Bears", "creature")
	attacker.Card.BasePower, attacker.Card.BaseToughness = 2, 2
	gs.Active = 0
	gameengine.CombatPhase(gs)
	gameengine.DrainStack(gs)
	if len(attacker.Counters) != 0 && attacker.Counters["+1/+1"] != 0 {
		t.Errorf("creature got counters %v from an empty Ozolith", attacker.Counters)
	}
	if n := oz.Flags["parser_gap"]; n != 0 {
		t.Errorf("Ozolith parser_gap flag = %d, want 0", n)
	}
}
