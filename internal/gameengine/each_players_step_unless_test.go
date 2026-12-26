package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "each player's <step>, ~ deals N damage to that player unless they
// <condition>" triggers did nothing: the unless rider kept them out of the
// "that player" residual shapes. Verbatim prod rows.
const stepUnlessRows = `{"name": "Furnace Punisher", "oracle_text": "Menace\nAt the beginning of each player's upkeep, this creature deals 2 damage to that player unless they control two or more basic lands.", "type_line": "Creature — Phyrexian Warrior", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Furnace Punisher", "abilities": [{"__ast_type__": "Keyword", "name": "menace", "args": [], "raw": "menace"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "player", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "trigger_tail_fragment", "args": ["'s upkeep, this creature deals 2 damage to that player unless they control two or more basic lands"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each player's upkeep, this creature deals 2 damage to that player unless they control two or more basic lands"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Skullcage", "oracle_text": "At the beginning of each opponent's upkeep, this artifact deals 2 damage to that player unless they have exactly three or exactly four cards in hand.", "type_line": "Artifact", "mana_cost": "{4}", "cmc": 4.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Skullcage", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "opponent", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "trigger_tail_fragment", "args": ["'s upkeep, this artifact deals 2 damage to that player unless they have exactly three or exactly four cards in hand"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each opponent's upkeep, this artifact deals 2 damage to that player unless they have exactly three or exactly four cards in hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func stepUnlessGame(t *testing.T, name string) *GameState {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(stepUnlessRows))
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
	p := addCreature(gs, 0, name, 3, 3)
	p.Card.AST = ast
	gs.Phase, gs.Step = "beginning", "upkeep"
	return gs
}

func TestEachPlayersStepUnless_FurnacePunisherBasicLands(t *testing.T) {
	gs := stepUnlessGame(t, "Furnace Punisher")
	addBasicLand(gs, 2, "mountain", "Mountain")
	FirePhaseTriggers(gs, "beginning", "upkeep")
	DrainStack(gs)
	if got := gs.Seats[2].Life; got != 18 {
		t.Fatalf("seat 2 life %d with one basic land, want 18", got)
	}
	gs2 := stepUnlessGame(t, "Furnace Punisher")
	addBasicLand(gs2, 2, "mountain", "Mountain")
	addBasicLand(gs2, 2, "forest", "Forest")
	FirePhaseTriggers(gs2, "beginning", "upkeep")
	DrainStack(gs2)
	if got := gs2.Seats[2].Life; got != 20 {
		t.Fatalf("seat 2 life %d with two basic lands, want 20 (unless clause holds)", got)
	}
}

func TestEachPlayersStepUnless_SkullcageExactHand(t *testing.T) {
	gs := stepUnlessGame(t, "Skullcage")
	gs.Seats[2].Hand = nil
	FirePhaseTriggers(gs, "beginning", "upkeep")
	DrainStack(gs)
	if got := gs.Seats[2].Life; got != 18 {
		t.Fatalf("seat 2 life %d with an empty hand, want 18", got)
	}
	gs2 := stepUnlessGame(t, "Skullcage")
	gs2.Seats[2].Hand = nil
	for i := 0; i < 3; i++ {
		gs2.Seats[2].Hand = append(gs2.Seats[2].Hand, &Card{Name: "Held", Owner: 2, Types: []string{"instant"}})
	}
	FirePhaseTriggers(gs2, "beginning", "upkeep")
	DrainStack(gs2)
	if got := gs2.Seats[2].Life; got != 20 {
		t.Fatalf("seat 2 life %d with exactly three cards, want 20", got)
	}
}
