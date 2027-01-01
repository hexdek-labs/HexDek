package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Placeholder abilities ("<per-card:forbidden_orchard_any_color>") did
// nothing: Forbidden Orchard made no mana and its tap trigger never gave
// an opponent the Spirit. The printed line at the ability's index now
// stands in (placeholder_oracle_text.go). Rows are verbatim; four seats.
const placeholderManaRows = `{"name": "Forbidden Orchard", "oracle_text": "{T}: Add one mana of any color.\nWhenever you tap this land for mana, target opponent creates a 1/1 colorless Spirit creature token.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Forbidden Orchard", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["<per-card:forbidden_orchard_any_color>"], "layer": null}, "timing_restriction": null, "raw": "<per-card:forbidden_orchard_any_color>"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "tap_for_mana", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["<per-card:forbidden_orchard_opp_gets_spirit_when_tapped>"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "<per-card:forbidden_orchard_opp_gets_spirit_when_tapped>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "City of Traitors", "oracle_text": "When you play another land, sacrifice this land.\n{T}: Add {C}{C}.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "City of Traitors", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "play_land", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["<per-card:city_traitors_sac_when_play_other_land>"], "layer": null}, "intervening_if": null, "raw": "<per-card:city_traitors_sac_when_play_other_land>"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["<add cc>"], "layer": null}, "timing_restriction": null, "raw": "{T}: Add {C}{C}."}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func placeholderManaLand(t *testing.T, name string) (*GameState, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(placeholderManaRows))
	if err != nil {
		t.Fatal(err)
	}
	a, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(605)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	return gs, addBattlefieldWithAST(gs, 0, name, 0, 0, a, "land")
}

func TestPlaceholderMana_ForbiddenOrchard(t *testing.T) {
	gs, orchard := placeholderManaLand(t, "Forbidden Orchard")
	if !TapLandForMana(gs, gs.Seats[0], orchard, nil) {
		t.Fatal("Forbidden Orchard taps for mana")
	}
	DrainStack(gs)
	if gs.Seats[0].ManaPool != 1 {
		t.Fatalf("one mana of any color, pool=%d", gs.Seats[0].ManaPool)
	}
	spirits := 0
	for i := 1; i < 4; i++ {
		for _, p := range gs.Seats[i].Battlefield {
			if p.IsCreature() {
				spirits++
			}
		}
	}
	if spirits != 1 {
		t.Fatalf("an opponent creates one 1/1 Spirit, got %d", spirits)
	}
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsCreature() {
			t.Fatal("the Spirit is the opponent's, not yours")
		}
	}
}

// Sibling (not on the benchmark): City of Traitors, "{T}: Add {C}{C}."
func TestPlaceholderMana_CityOfTraitors(t *testing.T) {
	gs, city := placeholderManaLand(t, "City of Traitors")
	if !TapLandForMana(gs, gs.Seats[0], city, nil) {
		t.Fatal("City of Traitors taps for mana")
	}
	if gs.Seats[0].ManaPool != 2 {
		t.Fatalf("{C}{C}, pool=%d", gs.Seats[0].ManaPool)
	}
}
