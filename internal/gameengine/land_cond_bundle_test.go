package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "{T}: Add {C}{C}. Activate only if you control five or more lands."
// (Temple of the False God): a restricted ability was counted as one mana,
// so the Temple added {C} instead of {C}{C}. Rows are verbatim exports.
const condBundleRows = `{"name": "Temple of the False God", "oracle_text": "{T}: Add {C}{C}. Activate only if you control five or more lands.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Temple of the False God", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}{c}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "activation_restriction", "args": ["activate only if you control five or more lands"], "layer": null}, "raw": "activate only if you control five or more lands"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Shrine of the Forsaken Gods", "oracle_text": "{T}: Add {C}.\n{T}: Add {C}{C}. Spend this mana only to cast colorless spells. Activate only if you control seven or more lands.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Shrine of the Forsaken Gods", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}{c}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "mana_restriction", "args": [], "layer": null}, "raw": "spend this mana only to cast colorless spells"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "activation_restriction", "args": ["activate only if you control seven or more lands"], "layer": null}, "raw": "activate only if you control seven or more lands"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func condBundleLand(t *testing.T, gs *GameState, seat int, name string) *Permanent {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(condBundleRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	p := &Permanent{Card: &Card{Name: name, Owner: seat, Types: []string{"land"}, TypeLine: "Land", AST: ast},
		Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(), Flags: map[string]int{}, Counters: map[string]int{}}
	gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
	return p
}

func addWastes(gs *GameState, seat, n int) {
	for i := 0; i < n; i++ {
		gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, &Permanent{
			Card:       &Card{Name: "Wastes", Owner: seat, Types: []string{"basic", "land"}, TypeLine: "Basic Land"},
			Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(), Flags: map[string]int{}, Counters: map[string]int{}})
	}
}

func TestCondBundle_TempleOfTheFalseGod(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(41)), nil)
	temple := condBundleLand(t, gs, 2, "Temple of the False God")
	addWastes(gs, 2, 4) // five lands with the Temple
	if !TapLandForMana(gs, gs.Seats[2], temple, nil) {
		t.Fatalf("Temple with five lands should tap for mana")
	}
	if got := EnsureTypedPool(gs.Seats[2]).Total(); got != 2 {
		t.Fatalf("Temple of the False God should add {C}{C}, pool=%d", got)
	}

	gs = NewGameState(4, rand.New(rand.NewSource(41)), nil)
	temple = condBundleLand(t, gs, 2, "Temple of the False God")
	addWastes(gs, 2, 3) // four lands
	if TapLandForMana(gs, gs.Seats[2], temple, nil) || EnsureTypedPool(gs.Seats[2]).Total() != 0 {
		t.Fatalf("Temple with four lands should add nothing")
	}
}

// Sibling (not on the benchmark): Shrine of the Forsaken Gods has a second,
// plain {C} ability, so its restricted {C}{C} is not a bundle for a plain
// tap.
func TestCondBundle_ShrineOfTheForsakenGodsPlainTap(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(41)), nil)
	shrine := condBundleLand(t, gs, 1, "Shrine of the Forsaken Gods")
	addWastes(gs, 1, 6)
	if !TapLandForMana(gs, gs.Seats[1], shrine, nil) {
		t.Fatalf("Shrine should tap for mana")
	}
	if got := EnsureTypedPool(gs.Seats[1]).Total(); got != 1 {
		t.Fatalf("a plain Shrine tap should add one unrestricted {C}, pool=%d", got)
	}
}
