package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "The number of equipped creatures you control" (Barret Wallace, Jor
// Kadeen): the counted phrase carried "to defending player" (no phrase
// stop for "defending") and the counter had no "equipped" adjective, so
// it counted 0. 4 seats; verbatim prod ast_dataset.jsonl rows.

func equippedCountGame(t *testing.T, name string) (*GameState, *Permanent) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(equippedCountRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get(name)
	if ast == nil {
		t.Fatalf("no AST for %s", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(101)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "combat", "declare_attackers"
	for i := range gs.Seats {
		gs.Seats[i].Life = 40
		gs.Seats[i].Library = []*Card{{Name: "Library Card", Owner: i}, {Name: "Library Card", Owner: i}}
	}
	src := addBattlefieldWithAST(gs, 0, name, 1, 1, ast, "legendary", "creature")
	for i := 0; i < 2; i++ {
		c := addBattlefield(gs, 0, "Equipped Ally", 2, 2, "creature")
		eq := addBattlefield(gs, 0, "Sword", 0, 0, "artifact", "equipment")
		eq.AttachedTo = c
	}
	addBattlefield(gs, 0, "Bare Ally", 2, 2, "creature")
	// An opponent's equipped creature doesn't count.
	oc := addBattlefield(gs, 1, "Opponent Knight", 2, 2, "creature")
	oc.Owner, oc.Card.Owner = 1, 1
	oe := addBattlefield(gs, 1, "Opponent Sword", 0, 0, "artifact", "equipment")
	oe.Owner, oe.Card.Owner = 1, 1
	oe.AttachedTo = oc
	src.Flags["attacking"] = 1
	SetAttackerDefender(src, 2)
	fireAttackTriggers(gs, 0, []*Permanent{src})
	DrainStack(gs)
	return gs, src
}

func TestEquippedCount_BarretWallaceDamage(t *testing.T) {
	gs, _ := equippedCountGame(t, "Barret Wallace")
	if gs.Seats[2].Life != 38 {
		t.Errorf("defending player's life %d, want 38 (2 equipped creatures)", gs.Seats[2].Life)
	}
	for _, i := range []int{0, 1, 3} {
		if gs.Seats[i].Life != 40 {
			t.Errorf("seat %d life %d, want 40", i, gs.Seats[i].Life)
		}
	}
}

func TestEquippedCount_JorKadeenPump(t *testing.T) {
	gs, jor := equippedCountGame(t, "Jor Kadeen, First Goldwarden")
	if p := gs.PowerOf(jor); p != 3 {
		t.Errorf("Jor Kadeen power %d after attacking, want 1+2", p)
	}
}

const equippedCountRows = `
{"name": "Barret Wallace", "oracle_text": "Reach\nWhenever Barret Wallace attacks, it deals damage equal to the number of equipped creatures you control to defending player.", "type_line": "Legendary Creature — Human Rebel", "mana_cost": "{3}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Barret Wallace", "abilities": [{"__ast_type__": "Keyword", "name": "reach", "args": [], "raw": "reach"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": "var", "target": {"__ast_type__": "Filter", "base": "defending", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever ~ attacks, it deals damage equal to the number of equipped creatures you control to defending player"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Jor Kadeen, First Goldwarden", "oracle_text": "Trample\nWhenever Jor Kadeen attacks, it gets +X/+X until end of turn, where X is the number of equipped creatures you control. Then if Jor Kadeen's power is 4 or greater, draw a card.", "type_line": "Legendary Creature — Human Rebel", "mana_cost": "{R}{W}", "cmc": 2.0, "colors": ["R", "W"], "ast": {"__ast_type__": "CardAST", "name": "Jor Kadeen, First Goldwarden", "abilities": [{"__ast_type__": "Keyword", "name": "trample", "args": [], "raw": "trample"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Buff", "kind": "buff", "power": 0, "toughness": 0, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["jor kadeen's power is 4 or greater"]}, "body": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever jor kadeen attacks, it gets +x/+x until end of turn, where x is the number of equipped creatures you control. then if jor kadeen's power is 4 or greater, draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
