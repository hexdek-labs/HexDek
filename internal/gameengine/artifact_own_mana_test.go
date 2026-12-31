package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// ApplyArtifactMana only knew rocks by name (Sol Ring, Signets, Moxen...).
// Any other artifact's own "{T}: Add ..." ability was never used when a
// cost was funded, so an Everflowing Chalice with two charge counters could
// not pay for anything. Rows are verbatim export entries.
const rockRows = `{"name": "Everflowing Chalice", "oracle_text": "Multikicker {2} (You may pay an additional {2} any number of times as you cast this spell.)\nThis artifact enters with a charge counter on it for each time it was kicked.\n{T}: Add {C} for each charge counter on this artifact.", "type_line": "Artifact", "mana_cost": "{0}", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Everflowing Chalice", "abilities": [{"__ast_type__": "Keyword", "name": "multikicker", "args": ["{2}"], "raw": "multikicker {2}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "etb_with_counters", "args": ["var", "charge", "for_each:time it was kicked"], "layer": null}, "raw": "this artifact enters with a charge counter on it for each time it was kicked"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "add_mana_per", "args": ["{C}", "charge counter on this artifact"], "layer": null}, "timing_restriction": null, "raw": "{t}: add {c} for each charge counter on this artifact"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mind Stone", "oracle_text": "{T}: Add {C}.\n{1}, {T}, Sacrifice this artifact: Draw a card.", "type_line": "Artifact", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Mind Stone", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{1}, {t}, sacrifice this artifact: draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func rockPerm(t *testing.T, gs *GameState, seat int, name string) *Permanent {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(rockRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	p := &Permanent{Card: &Card{Name: name, Owner: seat, Types: []string{"artifact"}, TypeLine: "Artifact", AST: ast},
		Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(), Flags: map[string]int{}, Counters: map[string]int{}}
	gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
	return p
}

func TestArtifactOwnMana_EverflowingChaliceTwoCounters(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(37)), nil)
	gs.Active, gs.Phase, gs.Step = 1, "main", "precombat_main"
	chalice := rockPerm(t, gs, 1, "Everflowing Chalice")
	chalice.Counters["charge"] = 2
	n, ok := ApplyArtifactMana(gs, gs.Seats[1], chalice)
	if !ok || n != 2 || !chalice.Tapped {
		t.Fatalf("Everflowing Chalice with two charge counters should tap for 2, got %d ok=%v tapped=%v", n, ok, chalice.Tapped)
	}
	if got := EnsureTypedPool(gs.Seats[1]).Total(); got != 2 {
		t.Fatalf("pool should hold 2, got %d", got)
	}
}

// Sibling (not on the benchmark): Mind Stone funds a cost.
func TestArtifactOwnMana_MindStoneFundsACost(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(37)), nil)
	gs.Active, gs.Phase, gs.Step = 3, "main", "precombat_main"
	stone := rockPerm(t, gs, 3, "Mind Stone")
	if !FundManaForCost(gs, gs.Seats[3], "{1}", 1, nil) {
		t.Fatalf("Mind Stone should fund a {1} cost")
	}
	if !stone.Tapped {
		t.Fatalf("Mind Stone should be tapped for the mana")
	}
}
