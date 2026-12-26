package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "At the beginning of each player's <step>, <effect on that player>"
// triggers whose effect exported as an inert trigger_tail_fragment
// (astload/trigger_tail_fragment.go, residual_that_player_step.go). Rows
// are verbatim prod ast_dataset.jsonl entries.
const eachPlayersStepFragmentRows = `
{"name": "Citadel of Pain", "oracle_text": "At the beginning of each player's end step, this enchantment deals X damage to that player, where X is the number of untapped lands they control.", "type_line": "Enchantment", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Citadel of Pain", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "player", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "trigger_tail_fragment", "args": ["'s end step, this enchantment deals x damage to that player, where x is the number of untapped lands they control"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each player's end step, this enchantment deals x damage to that player, where x is the number of untapped lands they control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Fevered Visions", "oracle_text": "At the beginning of each player's end step, that player draws a card. If the player is your opponent and has four or more cards in hand, this enchantment deals 2 damage to that player.", "type_line": "Enchantment", "mana_cost": "{1}{U}{R}", "cmc": 3.0, "colors": ["R", "U"], "ast": {"__ast_type__": "CardAST", "name": "Fevered Visions", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "player", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "trigger_tail_fragment", "args": ["'s end step, that player draws a card"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each player's end step, that player draws a card"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["the player is your opponent and has four or more cards in hand", "this enchantment deals 2 damage to that player"], "layer": null}, "raw": "if the player is your opponent and has four or more cards in hand, this enchantment deals 2 damage to that player"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Storm World", "oracle_text": "At the beginning of each player's upkeep, this enchantment deals X damage to that player, where X is 4 minus the number of cards in their hand.", "type_line": "World Enchantment", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Storm World", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "player", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "trigger_tail_fragment", "args": ["'s upkeep, this enchantment deals x damage to that player, where x is 4 minus the number of cards in their hand"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each player's upkeep, this enchantment deals x damage to that player, where x is 4 minus the number of cards in their hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Karma", "oracle_text": "At the beginning of each player's upkeep, this enchantment deals damage to that player equal to the number of Swamps they control.", "type_line": "Enchantment", "mana_cost": "{2}{W}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Karma", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "player", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "trigger_tail_fragment", "args": ["'s upkeep, this enchantment deals damage to that player equal to the number of swamps they control"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each player's upkeep, this enchantment deals damage to that player equal to the number of swamps they control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

// tailFragmentStepGame seats four players; seat 0 controls the named card
// and seat 2 is the active player.
func tailFragmentStepGame(t *testing.T, name string) *GameState {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(eachPlayersStepFragmentRows)))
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
	p.Card.Types = []string{"enchantment"}
	p.Card.AST = ast
	return gs
}

func tailFragmentStepLives(gs *GameState) [4]int {
	return [4]int{gs.Seats[0].Life, gs.Seats[1].Life, gs.Seats[2].Life, gs.Seats[3].Life}
}

func TestEachPlayersStep_CitadelOfPainUntappedLands(t *testing.T) {
	gs := tailFragmentStepGame(t, "Citadel of Pain")
	for i := 0; i < 4; i++ {
		addBasicLand(gs, 2, "mountain", "Mountain")
	}
	gs.Seats[2].Battlefield[len(gs.Seats[2].Battlefield)-1].Tapped = true
	addBasicLand(gs, 1, "mountain", "Mountain")
	gs.Phase, gs.Step = "ending", "end"
	FirePhaseTriggers(gs, "ending", "end")
	DrainStack(gs)
	if got, want := tailFragmentStepLives(gs), [4]int{20, 20, 17, 20}; got != want {
		t.Fatalf("lives %v after Citadel of Pain on seat 2's end step (3 untapped lands), want %v", got, want)
	}
}

func TestEachPlayersStep_KarmaCountsThatPlayersSwamps(t *testing.T) {
	gs := tailFragmentStepGame(t, "Karma")
	addBasicLand(gs, 2, "swamp", "Swamp")
	addBasicLand(gs, 2, "swamp", "Swamp")
	addBasicLand(gs, 2, "mountain", "Mountain")
	addBasicLand(gs, 0, "swamp", "Swamp")
	gs.Phase, gs.Step = "beginning", "upkeep"
	FirePhaseTriggers(gs, "beginning", "upkeep")
	DrainStack(gs)
	if got, want := tailFragmentStepLives(gs), [4]int{20, 20, 18, 20}; got != want {
		t.Fatalf("lives %v after Karma on seat 2's upkeep (2 swamps), want %v", got, want)
	}
}

func TestEachPlayersStep_StormWorldFourMinusHand(t *testing.T) {
	gs := tailFragmentStepGame(t, "Storm World")
	gs.Seats[2].Hand = append(gs.Seats[2].Hand, &Card{Name: "Shock", Owner: 2, Types: []string{"instant"}})
	gs.Phase, gs.Step = "beginning", "upkeep"
	FirePhaseTriggers(gs, "beginning", "upkeep")
	DrainStack(gs)
	if got, want := tailFragmentStepLives(gs), [4]int{20, 20, 17, 20}; got != want {
		t.Fatalf("lives %v after Storm World on seat 2's upkeep (1 card in hand), want %v", got, want)
	}
}

func TestEachPlayersStep_FeveredVisionsThatPlayerDraws(t *testing.T) {
	gs := tailFragmentStepGame(t, "Fevered Visions")
	gs.Phase, gs.Step = "ending", "end"
	FirePhaseTriggers(gs, "ending", "end")
	DrainStack(gs)
	for s, want := range []int{0, 0, 1, 0} {
		if got := len(gs.Seats[s].Hand); got != want {
			t.Fatalf("seat %d hand %d after Fevered Visions on seat 2's end step, want %d", s, got, want)
		}
	}
}
