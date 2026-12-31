package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "If you control an Urza's Mine and an Urza's Power-Plant, add {C}{C}{C}
// instead" was an if-tail static nothing read, and Planar Nexus ("This
// land is every nonbasic land type") was a placeholder. Rows are
// verbatim; four seats.
const tronRows = `{"name": "Planar Nexus", "oracle_text": "This land is every nonbasic land type. (Nonbasic land types include Cave, Desert, Gate, Lair, Locus, Mine, Power-Plant, Sphere, Tower, and Urza's.)\n{T}: Add {C}.\n{1}, {T}: Add one mana of any color.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Planar Nexus", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["planar_nexus_every_nonbasic_land_type"], "layer": null}, "raw": "<per-card:planar_nexus_every_nonbasic_land_type>"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{C}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{T}: Add {C}."}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["{1}"]}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["<per-card:planar_nexus_any_color>"], "layer": null}, "timing_restriction": null, "raw": "<per-card:planar_nexus_any_color>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Urza's Tower", "oracle_text": "{T}: Add {C}. If you control an Urza's Mine and an Urza's Power-Plant, add {C}{C}{C} instead.", "type_line": "Land — Urza's Tower", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Urza's Tower", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "controls_permanent", "args": ["an", "urza's mine and an urza's power-plant"], "layer": null}, "add {c}{c}{c} instead"], "layer": null}, "raw": "if you control an urza's mine and an urza's power-plant, add {c}{c}{c} instead"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Urza's Mine", "oracle_text": "{T}: Add {C}. If you control an Urza's Power-Plant and an Urza's Tower, add {C}{C} instead.", "type_line": "Land — Urza's Mine", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Urza's Mine", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "controls_permanent", "args": ["an", "urza's power-plant and an urza's tower"], "layer": null}, "add {c}{c} instead"], "layer": null}, "raw": "if you control an urza's power-plant and an urza's tower, add {c}{c} instead"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}
{"name": "Urza's Power Plant", "oracle_text": "{T}: Add {C}. If you control an Urza's Mine and an Urza's Tower, add {C}{C} instead.", "type_line": "Land — Urza's Power-Plant", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Urza's Power Plant", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "controls_permanent", "args": ["an", "urza's mine and an urza's tower"], "layer": null}, "add {c}{c} instead"], "layer": null}, "raw": "if you control an urza's mine and an urza's tower, add {c}{c} instead"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func tronGame(t *testing.T, lands ...[2]string) (*GameState, []*Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(tronRows))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(205)), nil)
	var out []*Permanent
	for _, l := range lands {
		a, ok := corpus.Get(l[0])
		if !ok {
			t.Fatalf("fixture missing %q", l[0])
		}
		p := addBattlefieldWithAST(gs, 2, l[0], 0, 0, a, "land")
		p.Card.TypeLine = l[1]
		RegisterContinuousEffectsForPermanent(gs, p)
		out = append(out, p)
	}
	gs.InvalidateCharacteristicsCache()
	return gs, out
}

func TestTron_PlanarNexusCompletesTower(t *testing.T) {
	gs, ls := tronGame(t, [2]string{"Urza's Tower", "land — urza's tower"}, [2]string{"Planar Nexus", "land"})
	if !gs.HasSubtypeOf(ls[1], "mine") || !gs.HasSubtypeOf(ls[1], "power-plant") || !gs.HasSubtypeOf(ls[1], "urza's") {
		t.Fatal("Planar Nexus is every nonbasic land type")
	}
	TapLandForMana(gs, gs.Seats[2], ls[0], nil)
	if got := EnsureTypedPool(gs.Seats[2]).Total(); got != 3 {
		t.Fatalf("Urza's Tower with Planar Nexus (a Mine and a Power-Plant) adds {C}{C}{C}, got %d", got)
	}
}

// Sibling (not on the benchmark): the real Tron, Mine and Power-Plant.
func TestTron_AssembledTronLands(t *testing.T) {
	gs, ls := tronGame(t, [2]string{"Urza's Tower", "land — urza's tower"},
		[2]string{"Urza's Mine", "land — urza's mine"}, [2]string{"Urza's Power Plant", "land — urza's power-plant"})
	TapLandForMana(gs, gs.Seats[2], ls[0], nil)
	TapLandForMana(gs, gs.Seats[2], ls[1], nil)
	TapLandForMana(gs, gs.Seats[2], ls[2], nil)
	if got := EnsureTypedPool(gs.Seats[2]).Total(); got != 7 {
		t.Fatalf("assembled Tron makes 3+2+2 = 7, got %d", got)
	}
	gs, ls = tronGame(t, [2]string{"Urza's Tower", "land — urza's tower"}, [2]string{"Urza's Mine", "land — urza's mine"})
	TapLandForMana(gs, gs.Seats[2], ls[0], nil)
	if got := EnsureTypedPool(gs.Seats[2]).Total(); got != 1 {
		t.Fatalf("without a Power-Plant the Tower makes 1, got %d", got)
	}
}
