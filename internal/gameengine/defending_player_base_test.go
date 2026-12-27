package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "It deals 1 damage to defending player" (Falkenrath Perforator,
// Tormentor's Helm, Simian Sling) and "defending player gets a poison
// counter" (Crypt Cobra, Swamp Mosquito, Suq'Ata Assassin) export the
// player as Filter{base: defending / defending_player}, which the player
// picker didn't know: the damage fell back to the first opponent and the
// poison went nowhere. Seat 0 attacks seat 3; every fallback lands on
// seat 1. 4 seats; verbatim prod rows (lane 28, #1847).

func defendingPlayerGame(t *testing.T, name string) (*GameState, *gameast.CardAST) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(defendingPlayerRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get(name)
	if ast == nil {
		t.Fatalf("no AST for %s", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(9)), nil)
	gs.Turn, gs.Active = 4, 0
	gs.Phase, gs.Step = "combat", "declare_attackers"
	return gs, ast
}

func defendingPlayerFire(gs *GameState, src *Permanent, ast *gameast.CardAST, event string) {
	for _, ab := range ast.Abilities {
		if tr, ok := ab.(*gameast.Triggered); ok && tr.Trigger.Event == event {
			PushTriggeredAbilityNode(gs, src, tr)
		}
	}
	DrainStack(gs)
}

func defendingPlayerAttacker(gs *GameState, name string, ast *gameast.CardAST) *Permanent {
	atk := addBattlefieldWithAST(gs, 0, name, 2, 2, ast, "creature")
	setPermFlag(atk, flagAttacking, true)
	SetAttackerDefender(atk, 3)
	return atk
}

func defendingPlayerLives(gs *GameState) []int {
	out := make([]int, len(gs.Seats))
	for i, s := range gs.Seats {
		out[i] = s.Life
	}
	return out
}

func defendingPlayerOnlySeat3(t *testing.T, gs *GameState, name string, check func(seat int) int, want int) {
	t.Helper()
	for s := 1; s <= 3; s++ {
		w := 0
		if s == 3 {
			w = want
		}
		if got := check(s); got != w {
			t.Errorf("%s: seat %d got %d, want %d", name, s, got, w)
		}
	}
}

func TestDefendingPlayer_DamageHitsTheAttackedPlayer(t *testing.T) {
	for _, tc := range []struct{ name, event string }{
		{"Falkenrath Perforator", "attack"},
		{"Simian Sling", "becomes_blocked"},
	} {
		gs, ast := defendingPlayerGame(t, tc.name)
		atk := defendingPlayerAttacker(gs, tc.name, ast)
		before := defendingPlayerLives(gs)
		defendingPlayerFire(gs, atk, ast, tc.event)
		defendingPlayerOnlySeat3(t, gs, tc.name, func(s int) int { return before[s] - gs.Seats[s].Life }, 1)
	}
}

// Tormentor's Helm: the Equipment's trigger; "it" is the equipped
// creature, and the defending player is the one it attacks.
func TestDefendingPlayer_TormentorsHelmHitsTheAttackedPlayer(t *testing.T) {
	gs, ast := defendingPlayerGame(t, "Tormentor's Helm")
	atk := defendingPlayerAttacker(gs, "Grizzly Bears", nil)
	helm := addBattlefieldWithAST(gs, 0, "Tormentor's Helm", 0, 0, ast, "artifact", "equipment")
	helm.AttachedTo = atk
	before := defendingPlayerLives(gs)
	defendingPlayerFire(gs, helm, ast, "becomes_blocked")
	defendingPlayerOnlySeat3(t, gs, "Tormentor's Helm", func(s int) int { return before[s] - gs.Seats[s].Life }, 1)
}

func TestDefendingPlayer_PoisonGoesToTheAttackedPlayer(t *testing.T) {
	for _, name := range []string{"Crypt Cobra", "Swamp Mosquito", "Suq'Ata Assassin"} {
		gs, ast := defendingPlayerGame(t, name)
		atk := defendingPlayerAttacker(gs, name, ast)
		defendingPlayerFire(gs, atk, ast, "attack_unblocked")
		defendingPlayerOnlySeat3(t, gs, name, func(s int) int { return gs.Seats[s].PoisonCounters }, 1)
	}
}

const defendingPlayerRows = `
{"name": "Falkenrath Perforator", "oracle_text": "Whenever this creature attacks, it deals 1 damage to defending player.", "type_line": "Creature — Vampire", "mana_cost": "{1}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Falkenrath Perforator", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "defending", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature attacks, it deals 1 damage to defending player"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Simian Sling", "oracle_text": "Equipped creature gets +1/+1.\nWhenever this creature or equipped creature becomes blocked, it deals 1 damage to defending player.\nReconfigure {2} ({2}: Attach to target creature you control; or unattach from a creature. Reconfigure only as a sorcery. While attached, this isn't a creature.)", "type_line": "Artifact Creature — Equipment Monkey", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Simian Sling", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "equip_buff", "args": [1, 1, {"__ast_type__": "Filter", "base": "equipped_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "equipped creature gets +1/+1"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "becomes_blocked", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "defending", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature or equipped creature becomes blocked, it deals 1 damage to defending player"}, {"__ast_type__": "Keyword", "name": "reconfigure", "args": ["{2}"], "raw": "reconfigure {2}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Tormentor's Helm", "oracle_text": "Equipped creature gets +1/+1.\nWhenever equipped creature becomes blocked, it deals 1 damage to defending player.\nEquip {1} ({1}: Attach to target creature you control. Equip only as a sorcery.)", "type_line": "Artifact — Equipment", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Tormentor's Helm", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "equip_buff", "args": [1, 1, {"__ast_type__": "Filter", "base": "equipped_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "equipped creature gets +1/+1"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "becomes_blocked", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "defending", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever equipped creature becomes blocked, it deals 1 damage to defending player"}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{1}"], "raw": "equip {1}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Crypt Cobra", "oracle_text": "Whenever this creature attacks and isn't blocked, defending player gets a poison counter. (A player with ten or more poison counters loses the game.)", "type_line": "Creature — Snake", "mana_cost": "{3}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Crypt Cobra", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack_unblocked", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "poison", "target": {"__ast_type__": "Filter", "base": "defending_player", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature attacks and isn't blocked, defending player gets a poison counter"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Swamp Mosquito", "oracle_text": "Flying\nWhenever this creature attacks and isn't blocked, defending player gets a poison counter. (A player with ten or more poison counters loses the game.)", "type_line": "Creature — Insect", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Swamp Mosquito", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack_unblocked", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "poison", "target": {"__ast_type__": "Filter", "base": "defending_player", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature attacks and isn't blocked, defending player gets a poison counter"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Suq'Ata Assassin", "oracle_text": "Fear (This creature can't be blocked except by artifact creatures and/or black creatures.)\nWhenever this creature attacks and isn't blocked, defending player gets a poison counter. (A player with ten or more poison counters loses the game.)", "type_line": "Creature — Human Assassin", "mana_cost": "{1}{B}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Suq'Ata Assassin", "abilities": [{"__ast_type__": "Keyword", "name": "fear", "args": [], "raw": "fear"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack_unblocked", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "poison", "target": {"__ast_type__": "Filter", "base": "defending_player", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature attacks and isn't blocked, defending player gets a poison counter"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
