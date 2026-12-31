package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Master of Cruelties: "Whenever this creature attacks a player and isn't
// blocked, that player's life total becomes 1. This creature assigns no
// combat damage this combat." The exporter left the sentence as a junk
// type_change after an attack trigger (the per_card stub had no Go
// handler). Candidate re-export row (attack_unblocked, set_life on that
// player, the second sentence as a continuation), 4 seats, seat 0 attacks
// seat 3 through the declare blockers step.
func masterGame(t *testing.T, name string) (*GameState, *Permanent) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(masterRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(21)), nil)
	gs.Turn, gs.Active = 4, 0
	gs.Phase, gs.Step = "combat", "declare_blockers"
	for _, s := range gs.Seats {
		s.Life = 40
	}
	atk := addBattlefieldWithAST(gs, 0, name, 5, 4, ast, "creature")
	setPermFlag(atk, flagAttacking, true)
	SetAttackerDefender(atk, 3)
	return gs, atk
}

func TestMasterOfCruelties_LifeBecomesOne(t *testing.T) {
	gs, atk := masterGame(t, "Master of Cruelties")
	fireBlockTriggers(gs, []*Permanent{atk}, map[*Permanent][]*Permanent{atk: nil})
	DrainStack(gs)
	if got := gs.Seats[3].Life; got != 1 {
		t.Fatalf("defending player at %d life, want 1", got)
	}
	for _, s := range []int{1, 2} {
		if gs.Seats[s].Life != 40 {
			t.Errorf("seat %d (not attacked) at %d life", s, gs.Seats[s].Life)
		}
	}
	gs.Step = "combat_damage"
	DealCombatDamageStep(gs, []*Permanent{atk}, map[*Permanent][]*Permanent{atk: nil}, false)
	if got := gs.Seats[3].Life; got != 1 {
		t.Errorf("Master of Cruelties assigned combat damage: defender at %d, want 1", got)
	}

	// Blocked: nothing happens.
	gs, atk = masterGame(t, "Master of Cruelties")
	wall := addBattlefieldWithAST(gs, 3, "Wall", 0, 6, &gameast.CardAST{Name: "Wall"}, "creature")
	fireBlockTriggers(gs, []*Permanent{atk}, map[*Permanent][]*Permanent{atk: {wall}})
	DrainStack(gs)
	if got := gs.Seats[3].Life; got != 40 {
		t.Errorf("blocked Master of Cruelties set the defender to %d", got)
	}
}

// Keeper of Tresserhorn through the whole declare blockers step: unblocked,
// the defender loses 2 and takes no combat damage from it.
func TestKeeperOfTresserhorn_UnblockedStep(t *testing.T) {
	gs, atk := masterGame(t, "Keeper of Tresserhorn")
	fireBlockTriggers(gs, []*Permanent{atk}, map[*Permanent][]*Permanent{atk: nil})
	DrainStack(gs)
	gs.Step = "combat_damage"
	DealCombatDamageStep(gs, []*Permanent{atk}, map[*Permanent][]*Permanent{atk: nil}, false)
	if got := gs.Seats[3].Life; got != 38 {
		t.Errorf("defender at %d life, want 38", got)
	}
}

const masterRows = `{"name": "Master of Cruelties", "oracle_text": "First strike, deathtouch\nThis creature can only attack alone.\nWhenever this creature attacks a player and isn't blocked, that player's life total becomes 1. This creature assigns no combat damage this combat.", "type_line": "Creature — Demon", "mana_cost": "{3}{B}{R}", "cmc": 5.0, "colors": ["B", "R"], "ast": {"__ast_type__": "CardAST", "name": "Master of Cruelties", "abilities": [{"__ast_type__": "Keyword", "name": "first strike", "args": [], "raw": "first strike"}, {"__ast_type__": "Keyword", "name": "deathtouch", "args": [], "raw": "deathtouch"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "master_cruelties_pair", "args": [], "layer": null}, "raw": "this creature can only attack alone"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack_unblocked", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "SetLife", "kind": "set_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "that_player", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature attacks a player and isn't blocked, that player's life total becomes 1"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "no_combat_damage_this_turn", "args": [], "layer": null}], "layer": null}, "raw": "this creature assigns no combat damage this combat"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Keeper of Tresserhorn", "oracle_text": "Whenever this creature attacks and isn't blocked, it assigns no combat damage this turn and defending player loses 2 life.", "type_line": "Creature — Avatar", "mana_cost": "{5}{B}", "cmc": 6.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Keeper of Tresserhorn", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack_unblocked", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "damage_effect", "args": ["it assigns no combat damage this turn and defending player loses 2 life"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature attacks and isn't blocked, it assigns no combat damage this turn and defending player loses 2 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
