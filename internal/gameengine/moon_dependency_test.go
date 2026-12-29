package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Under a moon (Magus of the Moon, Blood Moon) a nonbasic land that grants
// land types (Urborg, Yavimaya) is a Mountain with no abilities, so its
// grant does not exist — whichever entered first (CR 613.8a, 305.7).
// Real rows, four seats, both entry orders, plus a no-moon control.
func TestMoonDependency_LandGrantGoneUnderMoon(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(moonDependencyRows))
	if err != nil {
		t.Fatal(err)
	}
	enter := func(gs *GameState, seat int, name string, types ...string) *Permanent {
		ast, _ := corpus.Get(name)
		p := &Permanent{Card: &Card{Name: name, AST: ast, Owner: seat, Types: types}, Controller: seat, Owner: seat,
			Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
		RegisterContinuousEffectsForPermanent(gs, p)
		gs.InvalidateCharacteristicsCache()
		return p
	}
	is := func(gs *GameState, p *Permanent, sub string) bool {
		for _, s := range GetEffectiveCharacteristics(gs, p).Subtypes {
			if strings.EqualFold(s, sub) {
				return true
			}
		}
		return false
	}
	for _, tc := range []struct {
		moon, grant, granted string
		moonFirst            bool
	}{
		{"Magus of the Moon", "Urborg, Tomb of Yawgmoth", "swamp", true},
		{"Magus of the Moon", "Urborg, Tomb of Yawgmoth", "swamp", false},
		{"Blood Moon", "Yavimaya, Cradle of Growth", "forest", true},
		{"Blood Moon", "Yavimaya, Cradle of Growth", "forest", false},
		{"", "Urborg, Tomb of Yawgmoth", "swamp", false},
	} {
		gs := NewGameState(4, rand.New(rand.NewSource(53)), nil)
		// A basic land of a type the grant does not already give it.
		basicName, basicType := "Forest", "forest"
		if tc.granted == "forest" {
			basicName, basicType = "Plains", "plains"
		}
		forest := enter(gs, 1, basicName, "basic", "land", basicType)
		vents := enter(gs, 2, "Steam Vents", "land", "island", "mountain")
		var grant *Permanent
		addMoon := func() {
			switch tc.moon {
			case "Magus of the Moon":
				enter(gs, 3, tc.moon, "creature", "human", "wizard")
			case "Blood Moon":
				enter(gs, 3, tc.moon, "enchantment")
			}
		}
		if tc.moonFirst {
			addMoon()
			grant = enter(gs, 0, tc.grant, "legendary", "land")
		} else {
			grant = enter(gs, 0, tc.grant, "legendary", "land")
			addMoon()
		}
		label := tc.moon + " + " + tc.grant
		if tc.moon == "" {
			if !is(gs, forest, tc.granted) || !is(gs, vents, tc.granted) {
				t.Errorf("%s alone: basic land %s=%v, Steam Vents %s=%v; want both", tc.grant, tc.granted, is(gs, forest, tc.granted), tc.granted, is(gs, vents, tc.granted))
			}
			continue
		}
		if is(gs, forest, tc.granted) {
			t.Errorf("%s (moon first=%v): the basic %s is a %s, but the grant has no source ability", label, tc.moonFirst, basicName, tc.granted)
		}
		if is(gs, grant, tc.granted) || !is(gs, grant, "mountain") {
			t.Errorf("%s (moon first=%v): %s is %v, want just a Mountain", label, tc.moonFirst, tc.grant, GetEffectiveCharacteristics(gs, grant).Subtypes)
		}
		if is(gs, vents, tc.granted) || is(gs, vents, "island") || !is(gs, vents, "mountain") {
			t.Errorf("%s (moon first=%v): Steam Vents is %v, want just a Mountain", label, tc.moonFirst, GetEffectiveCharacteristics(gs, vents).Subtypes)
		}
	}
}

const moonDependencyRows = `{"name": "Steam Vents", "oracle_text": "({T}: Add {U} or {R}.)\nAs this land enters, you may pay 2 life. If you don't, it enters tapped.", "type_line": "Land — Island Mountain", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Steam Vents", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "paid_optional_cost", "args": ["pay 2 life"]}, "body": {"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": {"__ast_type__": "Modification", "kind": "self_enters_tapped", "args": [], "layer": null}}, "intervening_if": null, "timing_restriction": null, "raw": "as this land enters, you may pay 2 life. if you don't, it enters tapped"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Magus of the Moon", "oracle_text": "Nonbasic lands are Mountains.", "type_line": "Creature — Human Wizard", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Magus of the Moon", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "nonbasic_become", "args": ["mountain"], "layer": null}, "raw": "nonbasic lands are mountains"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Yavimaya, Cradle of Growth", "oracle_text": "Each land is a Forest in addition to its other land types.", "type_line": "Legendary Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Yavimaya, Cradle of Growth", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["each land is a forest in addition to its other land types"], "layer": null}, "raw": "each land is a forest in addition to its other land types"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Blood Moon", "oracle_text": "Nonbasic lands are Mountains.", "type_line": "Enchantment", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Blood Moon", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "nonbasic_become", "args": ["mountain"], "layer": null}, "raw": "nonbasic lands are mountains"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Forest", "oracle_text": "({T}: Add {G}.)", "type_line": "Basic Land — Forest", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Forest", "abilities": [], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Urborg, Tomb of Yawgmoth", "oracle_text": "Each land is a Swamp in addition to its other land types.", "type_line": "Legendary Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Urborg, Tomb of Yawgmoth", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["each land is a swamp in addition to its other land types"], "layer": null}, "raw": "each land is a swamp in addition to its other land types"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
