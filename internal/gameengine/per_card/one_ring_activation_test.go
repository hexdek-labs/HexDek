package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// The One Ring's "{T}: Put a burden counter on The One Ring, then draw a
// card for each burden counter" through the LIVE dispatcher
// (gameengine.ActivateAbility). The dispatcher pays {T} before the per_card
// hook, and the hook aborted on "already tapped", so in real games the
// ring drew nothing; only the AST CounterMod ran (one burden counter).
// Row is verbatim prod ast_dataset.jsonl (export 2026-10-16).
const oneRingActivationRow = `
{"name": "The One Ring", "oracle_text": "Indestructible\nWhen The One Ring enters, if you cast it, you gain protection from everything until your next turn.\nAt the beginning of your upkeep, you lose 1 life for each burden counter on The One Ring.\n{T}: Put a burden counter on The One Ring, then draw a card for each burden counter on The One Ring.", "type_line": "Legendary Artifact", "mana_cost": "{4}", "cmc": 4.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "The One Ring", "abilities": [{"__ast_type__": "Keyword", "name": "indestructible", "args": [], "raw": "indestructible"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "conditional_effect", "args": ["if you cast it, you gain protection from everything until your next turn"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when ~ enters, if you cast it, you gain protection from everything until your next turn"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "lose_life_per", "args": [1, "x"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, you lose 1 life for each burden counter on ~"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "burden", "target": {"__ast_type__": "Filter", "base": "thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{t}: put a burden counter on ~, then draw a card for each burden counter on ~"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestOneRing_ActivationDrawsPerBurdenCounter(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(oneRingActivationRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("The One Ring")
	gs := newGame(t, 2)
	for i := 0; i < 20; i++ {
		gs.Seats[0].Library = append(gs.Seats[0].Library, &gameengine.Card{Name: "Filler", Owner: 0})
	}
	ring := addPerm(gs, 0, "The One Ring", "legendary", "artifact")
	ring.Card.AST = ast
	gs.Active = 0
	for activation, wantDraw := range []int{1, 2, 3} {
		ring.Tapped = false
		hand := len(gs.Seats[0].Hand)
		if err := gameengine.ActivateAbility(gs, 0, ring, oneRingTapIdx(t, ring), nil); err != nil {
			t.Fatalf("activation %d: %v", activation+1, err)
		}
		gameengine.DrainStack(gs)
		if got := ring.Counters["burden"]; got != activation+1 {
			t.Errorf("activation %d: burden counters = %d, want %d (one per activation)", activation+1, got, activation+1)
		}
		if got := len(gs.Seats[0].Hand) - hand; got != wantDraw {
			t.Errorf("activation %d: drew %d, want %d", activation+1, got, wantDraw)
		}
		if !ring.Tapped {
			t.Errorf("activation %d: ring should be tapped", activation+1)
		}
	}
}

func oneRingTapIdx(t *testing.T, ring *gameengine.Permanent) int {
	t.Helper()
	for i, ab := range ring.Card.AST.Abilities {
		if _, ok := ab.(*gameast.Activated); ok {
			return i
		}
	}
	t.Fatal("The One Ring has no activated ability in the AST")
	return -1
}
