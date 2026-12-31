package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "... at the beginning of the next end step" exported as a separate marker
// right after the ability: the action happened at once. It now waits for
// the end step. Rows are verbatim export entries; 4 seats.
const deferredRows = `
{"name": "Giant Caterpillar", "oracle_text": "{G}, Sacrifice this creature: Create a 1/1 green Insect creature token with flying named Butterfly at the beginning of the next end step.", "type_line": "Creature — Insect", "mana_cost": "{3}{G}", "cmc": 4.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Giant Caterpillar", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [1, 1], "types": ["insect"], "color": ["G"], "keywords": ["flying"], "is_copy_of": null, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "{g}, sacrifice this creature: create a 1/1 green insect creature token with flying named butterfly"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "delayed_trigger", "args": ["at the beginning of the next end step"], "layer": null}, "raw": "at the beginning of the next end step"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Rukh Egg", "oracle_text": "When this creature dies, create a 4/4 red Bird creature token with flying at the beginning of the next end step.", "type_line": "Creature — Bird Egg", "mana_cost": "{3}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Rukh Egg", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "die", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [4, 4], "types": ["bird"], "color": ["R"], "keywords": ["flying"], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature dies, create a 4/4 red bird creature token with flying"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "delayed_trigger", "args": ["at the beginning of the next end step"], "layer": null}, "raw": "at the beginning of the next end step"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func deferredGame(t *testing.T, name string) (*GameState, *Permanent) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(deferredRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(157)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	gs.Seats[0].ManaPool = 3
	gs.Seats[0].Mana = &ColoredManaPool{G: 3}
	return gs, addBattlefieldWithAST(gs, 0, name, 3, 3, ast, "creature")
}

func deferredTokens(gs *GameState, sub string) int {
	n := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() && p.Card != nil && strings.Contains(strings.ToLower(p.Card.Name), sub) {
			n++
		}
	}
	return n
}

func TestDeferredMarker_RukhEggBirdAtEndStep(t *testing.T) {
	gs, egg := deferredGame(t, "Rukh Egg")
	DestroyPermanent(gs, egg, nil)
	StateBasedActions(gs)
	DrainStack(gs)
	if n := deferredTokens(gs, "bird"); n != 0 {
		t.Fatalf("the Bird comes at the next end step, not now: %d", n)
	}
	gs.Phase, gs.Step = "ending", "end"
	FireDelayedTriggers(gs, gs.Phase, gs.Step)
	DrainStack(gs)
	if n := deferredTokens(gs, "bird"); n != 1 {
		t.Fatalf("one Bird at the end step, got %d", n)
	}
}

// Sibling (not on the benchmark): Giant Caterpillar's activated ability
// makes its Insect at the next end step.
func TestDeferredMarker_GiantCaterpillar(t *testing.T) {
	gs, cat := deferredGame(t, "Giant Caterpillar")
	if err := ActivateAbility(gs, 0, cat, 0, nil); err != nil {
		t.Fatalf("activate: %v", err)
	}
	DrainStack(gs)
	if n := deferredTokens(gs, "insect"); n != 0 {
		t.Fatalf("the Insect comes at the next end step, not now: %d", n)
	}
	gs.Phase, gs.Step = "ending", "end"
	FireDelayedTriggers(gs, gs.Phase, gs.Step)
	DrainStack(gs)
	if n := deferredTokens(gs, "insect"); n != 1 {
		t.Fatalf("one Insect at the end step, got %d", n)
	}
}
