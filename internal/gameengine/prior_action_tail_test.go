package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "If you can't / If the player can't, <effect>" after a triggered
// ability's action (prior_action_tail.go): the exporter writes the
// sentence as an if_intervening_tail static that nothing read, so Eldrazi
// Monument never sacrificed itself and Lord of the Pit never hit its
// controller. Verbatim live 2026-12-29 rows, 4 seats, the permanent on
// seat 0; the trigger is resolved off the stack.
func priorTailSetup(t *testing.T, name string, types ...string) (*GameState, *Permanent, *gameast.Triggered) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(priorTailRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(31)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "beginning", "upkeep"
	for _, s := range gs.Seats {
		s.Life = 40
	}
	p := &Permanent{Card: &Card{Name: name, AST: ast, Owner: 0, Types: types, BasePower: 7, BaseToughness: 7},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, p)
	for _, ab := range ast.Abilities {
		if tr, ok := ab.(*gameast.Triggered); ok {
			return gs, p, tr
		}
	}
	t.Fatalf("%s has no trigger", name)
	return nil, nil, nil
}

func priorTailResolve(gs *GameState, p *Permanent, tr *gameast.Triggered) {
	gs.Stack = append(gs.Stack, &StackItem{ID: 900, Controller: p.Controller, Source: p, Effect: tr.Effect, Trigger: tr, Kind: "triggered"})
	DrainStack(gs)
}

func priorTailOnBattlefield(gs *GameState, p *Permanent) bool {
	for _, q := range gs.Seats[p.Controller].Battlefield {
		if q == p {
			return true
		}
	}
	return false
}

func TestPriorActionTail_EldraziMonument(t *testing.T) {
	// A creature to sacrifice: it goes, the Monument stays.
	gs, mon, tr := priorTailSetup(t, "Eldrazi Monument", "artifact")
	bear := &Permanent{Card: &Card{Name: "Bear", Owner: 0, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, bear)
	priorTailResolve(gs, mon, tr)
	if priorTailOnBattlefield(gs, bear) || !priorTailOnBattlefield(gs, mon) {
		t.Fatalf("with a creature: bear on battlefield=%v (want false), Monument=%v (want true)",
			priorTailOnBattlefield(gs, bear), priorTailOnBattlefield(gs, mon))
	}
	// No creature: the Monument is sacrificed.
	gs, mon, tr = priorTailSetup(t, "Eldrazi Monument", "artifact")
	priorTailResolve(gs, mon, tr)
	if priorTailOnBattlefield(gs, mon) {
		t.Errorf("Eldrazi Monument survived an upkeep with no creature to sacrifice")
	}
}

func TestPriorActionTail_LordOfThePit(t *testing.T) {
	gs, lord, tr := priorTailSetup(t, "Lord of the Pit", "creature", "demon")
	priorTailResolve(gs, lord, tr)
	if gs.Seats[0].Life != 33 {
		t.Errorf("Lord of the Pit with nothing else to sacrifice: controller at %d life, want 33", gs.Seats[0].Life)
	}
	gs, lord, tr = priorTailSetup(t, "Lord of the Pit", "creature", "demon")
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, &Permanent{Card: &Card{Name: "Thrull", Owner: 0, Types: []string{"creature"}, BasePower: 1, BaseToughness: 1},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}})
	priorTailResolve(gs, lord, tr)
	if gs.Seats[0].Life != 40 || !priorTailOnBattlefield(gs, lord) {
		t.Errorf("with a Thrull to sacrifice: life %d (want 40), Lord on battlefield=%v", gs.Seats[0].Life, priorTailOnBattlefield(gs, lord))
	}
}

const priorTailRows = `{"name": "Woebringer Demon", "oracle_text": "Flying\nAt the beginning of each player's upkeep, that player sacrifices a creature of their choice. If the player can't, sacrifice this creature.", "type_line": "Creature — Demon", "mana_cost": "{3}{B}{B}", "cmc": 5.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Woebringer Demon", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "player", "controller": null, "condition": null}, "effect": {"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "that_player_choice"}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each player's upkeep, that player sacrifices a creature of their choice"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "prev_action_response", "args": ["the_player", "deny"], "layer": null}, "sacrifice this creature"], "layer": null}, "raw": "if the player can't, sacrifice this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Eldrazi Monument", "oracle_text": "Creatures you control get +1/+1 and have flying and indestructible.\nAt the beginning of your upkeep, sacrifice a creature. If you can't, sacrifice this artifact.", "type_line": "Artifact", "mana_cost": "{5}", "cmc": 5.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Eldrazi Monument", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [1, 1], "layer": null}, "raw": "creatures you control get +1/+1 and have flying and indestructible"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "controller"}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, sacrifice a creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "prev_action_response", "args": ["you", "deny"], "layer": null}, "sacrifice this artifact"], "layer": null}, "raw": "if you can't, sacrifice this artifact"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Lord of the Pit", "oracle_text": "Flying, trample\nAt the beginning of your upkeep, sacrifice a creature other than this creature. If you can't, this creature deals 7 damage to you.", "type_line": "Creature — Demon", "mana_cost": "{4}{B}{B}{B}", "cmc": 7.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Lord of the Pit", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Keyword", "name": "trample", "args": [], "raw": "trample"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "creature other than this creature", "quantifier": "one", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "controller"}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, sacrifice a creature other than this creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "prev_action_response", "args": ["you", "deny"], "layer": null}, "this creature deals 7 damage to you"], "layer": null}, "raw": "if you can't, this creature deals 7 damage to you"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
