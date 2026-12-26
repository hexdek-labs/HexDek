package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "At the beginning of each player's upkeep, if that player has <...>,
// <effect>" triggers were left inert (#1683 skipped intervening-if
// fragments). Verbatim prod rows.
const stepIfRows = `{"name": "Paupers' Cage", "oracle_text": "At the beginning of each opponent's upkeep, if that player has two or fewer cards in hand, this artifact deals 2 damage to that player.", "type_line": "Artifact", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Paupers' Cage", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "opponent", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "trigger_tail_fragment", "args": ["'s upkeep, if that player has two or fewer cards in hand, this artifact deals 2 damage to that player"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each opponent's upkeep, if that player has two or fewer cards in hand, this artifact deals 2 damage to that player"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Hollowborn Barghest", "oracle_text": "At the beginning of your upkeep, if you have no cards in hand, each opponent loses 2 life.\nAt the beginning of each opponent's upkeep, if that player has no cards in hand, they lose 2 life.", "type_line": "Creature — Demon Dog", "mana_cost": "{5}{B}{B}", "cmc": 7.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Hollowborn Barghest", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["you have no cards in hand"]}, "body": {"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 2, "target": {"__ast_type__": "Filter", "base": "opponent", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, if you have no cards in hand, each opponent loses 2 life"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "opponent", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "trigger_tail_fragment", "args": ["'s upkeep, if that player has no cards in hand, they lose 2 life"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each opponent's upkeep, if that player has no cards in hand, they lose 2 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ghirapur Orrery", "oracle_text": "Each player may play an additional land on each of their turns.\nAt the beginning of each player's upkeep, if that player has no cards in hand, that player draws three cards.", "type_line": "Artifact", "mana_cost": "{4}", "cmc": 4.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Ghirapur Orrery", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["each player may play an additional land on each of their turns"], "layer": null}, "raw": "each player may play an additional land on each of their turns"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "player", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "trigger_tail_fragment", "args": ["'s upkeep, if that player has no cards in hand, that player draws three cards"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each player's upkeep, if that player has no cards in hand, that player draws three cards"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Rivalry", "oracle_text": "At the beginning of each player's upkeep, if that player controls more lands than each other player, this enchantment deals 2 damage to them.", "type_line": "Enchantment", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Rivalry", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "player", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "trigger_tail_fragment", "args": ["'s upkeep, if that player controls more lands than each other player, this enchantment deals 2 damage to them"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each player's upkeep, if that player controls more lands than each other player, this enchantment deals 2 damage to them"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

// stepIfGame seats four players; seat 0 controls the named card and seat 2
// is the active player.
func stepIfGame(t *testing.T, name string) *GameState {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(stepIfRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no AST row for %q", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(7)), nil)
	gs.Turn, gs.Active = 6, 2
	for s := 0; s < 4; s++ {
		fillLibrary(gs, s, 10)
	}
	p := addCreature(gs, 0, name, 1, 1)
	p.Card.Types = []string{"artifact"}
	p.Card.AST = ast
	gs.Phase, gs.Step = "beginning", "upkeep"
	return gs
}

func stepIfHand(gs *GameState, seat, n int) {
	gs.Seats[seat].Hand = nil
	for i := 0; i < n; i++ {
		gs.Seats[seat].Hand = append(gs.Seats[seat].Hand, &Card{Name: "Held", Owner: seat, Types: []string{"instant"}})
	}
}

func TestEachPlayersStepIf_PaupersCageTwoOrFewer(t *testing.T) {
	gs := stepIfGame(t, "Paupers' Cage")
	stepIfHand(gs, 2, 2)
	FirePhaseTriggers(gs, "beginning", "upkeep")
	DrainStack(gs)
	if got := gs.Seats[2].Life; got != 18 {
		t.Fatalf("seat 2 life %d with two cards in hand, want 18", got)
	}
	gs2 := stepIfGame(t, "Paupers' Cage")
	stepIfHand(gs2, 2, 3)
	FirePhaseTriggers(gs2, "beginning", "upkeep")
	DrainStack(gs2)
	if got := gs2.Seats[2].Life; got != 20 {
		t.Fatalf("seat 2 life %d with three cards in hand, want 20 (condition false)", got)
	}
}

func TestEachPlayersStepIf_HollowbornBarghestNoCards(t *testing.T) {
	gs := stepIfGame(t, "Hollowborn Barghest")
	stepIfHand(gs, 2, 0)
	stepIfHand(gs, 0, 4)
	FirePhaseTriggers(gs, "beginning", "upkeep")
	DrainStack(gs)
	if got := gs.Seats[2].Life; got != 18 {
		t.Fatalf("seat 2 life %d with no cards in hand, want 18", got)
	}
	if got := gs.Seats[0].Life; got != 20 {
		t.Fatalf("controller life %d, want 20 (only that player loses life)", got)
	}
}

func TestEachPlayersStepIf_GhirapurOrreryDrawsThree(t *testing.T) {
	gs := stepIfGame(t, "Ghirapur Orrery")
	stepIfHand(gs, 2, 0)
	FirePhaseTriggers(gs, "beginning", "upkeep")
	DrainStack(gs)
	if got := len(gs.Seats[2].Hand); got != 3 {
		t.Fatalf("seat 2 hand %d after an empty-handed upkeep, want 3", got)
	}
}
