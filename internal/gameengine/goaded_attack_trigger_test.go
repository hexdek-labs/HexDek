package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Vengeful Ancestor: "Whenever a goaded creature attacks, it deals 1
// damage to its controller." The parser drops the actor phrase (a bare
// `attack` event), so the trigger fired for the Ancestor's OWN attacks
// and never for a goaded creature's; and its damage target ("its") named
// no player. 4 seats; verbatim prod ast_dataset.jsonl row.

func vengefulAncestorGame(t *testing.T) (*GameState, *Permanent) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(goadedAttackRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Vengeful Ancestor")
	gs := NewGameState(4, rand.New(rand.NewSource(79)), nil)
	gs.Turn, gs.Active = 5, 0
	for i := range gs.Seats {
		gs.Seats[i].Life = 40
		gs.Seats[i].Library = []*Card{{Name: "Library Card", Owner: i}}
	}
	anc := addBattlefieldWithAST(gs, 0, "Vengeful Ancestor", 3, 3, ast, "creature")
	return gs, anc
}

func TestGoadedAttackTrigger_NotOnTheAncestorsOwnAttack(t *testing.T) {
	gs, anc := vengefulAncestorGame(t)
	gs.Phase, gs.Step = "combat", "declare_attackers"
	fireAttackTriggers(gs, 0, []*Permanent{anc})
	DrainStack(gs)
	for i := range gs.Seats {
		if gs.Seats[i].Life != 40 {
			t.Errorf("seat %d life %d after the (ungoaded) Ancestor attacked, want 40", i, gs.Seats[i].Life)
		}
	}
}

func TestGoadedAttackTrigger_GoadedCreatureHurtsItsController(t *testing.T) {
	gs, _ := vengefulAncestorGame(t)
	gs.Turn, gs.Active = 6, 2
	gs.Phase, gs.Step = "combat", "declare_attackers"
	goaded := addBattlefield(gs, 2, "Goaded Bear", 2, 2, "creature")
	goaded.Owner, goaded.Card.Owner = 2, 2
	GoadCreature(gs, 0, goaded)
	plain := addBattlefield(gs, 2, "Plain Bear", 2, 2, "creature")
	plain.Owner, plain.Card.Owner = 2, 2
	fireAttackTriggers(gs, 2, []*Permanent{goaded, plain})
	DrainStack(gs)
	if gs.Seats[2].Life != 39 {
		t.Errorf("seat 2 life %d, want 39 (one goaded attacker deals 1 to its controller)", gs.Seats[2].Life)
	}
	for _, i := range []int{0, 1, 3} {
		if gs.Seats[i].Life != 40 {
			t.Errorf("seat %d life %d, want 40", i, gs.Seats[i].Life)
		}
	}
}

const goadedAttackRows = `
{"name": "Vengeful Ancestor", "oracle_text": "Flying\nWhenever this creature enters or attacks, goad target creature. (Until your next turn, that creature attacks each combat if able and attacks a player other than you if able.)\nWhenever a goaded creature attacks, it deals 1 damage to its controller.", "type_line": "Creature — Spirit Dragon", "mana_cost": "{2}{R}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Vengeful Ancestor", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "enter_or_attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "goad", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_next_turn"}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature enters or attacks, goad target creature"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "its", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a goaded creature attacks, it deals 1 damage to its controller"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
