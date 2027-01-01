package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Station refused every Planet land ("not_spacecraft"): CR 702.184a makes
// station an ability of whatever permanent has it, tapping "another
// untapped creature you control". Rows are verbatim; four seats.
const planetStationRows = `{"name": "Evendo, Waking Haven", "oracle_text": "This land enters tapped.\n{T}: Add {G}.\nStation (Tap another creature you control: Put charge counters equal to its power on this Planet. Station only as a sorcery.)\n12+ | {G}, {T}: Add {G} for each creature you control.", "type_line": "Land — Planet", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Evendo, Waking Haven", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_enters_tapped", "args": [], "layer": null}, "raw": "this land enters tapped"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {g}"}, {"__ast_type__": "Keyword", "name": "station", "args": [], "raw": "station"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["12+ | {g}"]}, "effect": {"__ast_type__": "Modification", "kind": "add_mana_per", "args": ["{G}", "creature you control"], "layer": null}, "timing_restriction": null, "raw": "12+ | {g}, {t}: add {g} for each creature you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Kavaron, Memorial World", "oracle_text": "This land enters tapped.\n{T}: Add {R}.\nStation (Tap another creature you control: Put charge counters equal to its power on this Planet. Station only as a sorcery.)\n12+ | {1}{R}, {T}, Sacrifice a land: Create a 2/2 colorless Robot artifact creature token, then creatures you control get +1/+0 and gain haste until end of turn.", "type_line": "Land — Planet", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Kavaron, Memorial World", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_enters_tapped", "args": [], "layer": null}, "raw": "this land enters tapped"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {r}"}, {"__ast_type__": "Keyword", "name": "station", "args": [], "raw": "station"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "land", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["12+ | {1}{r}"]}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["create a 2/2 colorless robot artifact creature token, then creatures you control get +1/+0 and gain haste until end of turn"], "layer": null}, "timing_restriction": null, "raw": "12+ | {1}{r}, {t}, sacrifice a land: create a 2/2 colorless robot artifact creature token, then creatures you control get +1/+0 and gain haste until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func planetStation(t *testing.T, name string) (*Permanent, *Permanent, error) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(planetStationRows))
	if err != nil {
		t.Fatal(err)
	}
	a, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(7021)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	planet := addBattlefieldWithAST(gs, 0, name, 0, 0, a, "land")
	planet.Card.TypeLine = "Land — Planet"
	wurm := addBattlefield(gs, 0, "Craw Wurm", 6, 4, "creature", "wurm")
	return planet, wurm, ActivateStation(gs, 0, planet, wurm)
}

func TestPlanetStation_Evendo(t *testing.T) {
	planet, wurm, err := planetStation(t, "Evendo, Waking Haven")
	if err != nil {
		t.Fatalf("Evendo can station: %v", err)
	}
	if planet.Counters["charge"] != 6 || !wurm.Tapped {
		t.Fatalf("six charge counters from the tapped 6-power Wurm: counters=%d tapped=%v", planet.Counters["charge"], wurm.Tapped)
	}
}

// Sibling (not on the benchmark): Kavaron, Memorial World.
func TestPlanetStation_Kavaron(t *testing.T) {
	planet, _, err := planetStation(t, "Kavaron, Memorial World")
	if err != nil || planet.Counters["charge"] != 6 {
		t.Fatalf("Kavaron stations: err=%v counters=%d", err, planet.Counters["charge"])
	}
}
