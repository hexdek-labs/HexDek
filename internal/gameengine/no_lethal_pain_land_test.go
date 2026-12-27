package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r20 g1903 #889-#910: at 1 life the auto-payer tapped City of Brass
// ("{T}: Add one mana of any color. City of Brass deals 1 damage to you")
// to pay a 3-mana ability while other sources sat unused, and its
// controller died. A land is never tapped into lethal pain. Verbatim prod
// rows, 4 seats.
func TestNoLethalPainLandTap(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(painLandRows))
	if err != nil {
		t.Fatal(err)
	}
	land := func(gs *GameState, name string) *Permanent {
		ast, _ := corpus.Get(name)
		types := []string{"land"}
		if name == "Mountain" {
			types = append(types, "basic", "mountain")
		}
		p := &Permanent{Card: &Card{Name: name, AST: ast, Owner: 3, Types: types},
			Controller: 3, Owner: 3, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		gs.Seats[3].Battlefield = append(gs.Seats[3].Battlefield, p)
		return p
	}
	cases := []struct {
		name       string
		life       int
		mountain   bool
		wantFunded bool
		wantLife   int
		cityTapped bool
	}{
		{"1 life, Mountain available", 1, true, true, 1, false},
		{"1 life, only City of Brass", 1, false, false, 1, false},
		{"5 life, only City of Brass", 5, false, true, 4, true},
	}
	for _, tc := range cases {
		gs := NewGameState(4, rand.New(rand.NewSource(20)), nil)
		gs.Active, gs.Turn = 3, 35
		gs.Seats[3].Life = tc.life
		city := land(gs, "City of Brass")
		if tc.mountain {
			land(gs, "Mountain")
		}
		funded := fundResponseMana(gs, gs.Seats[3], 1, nil, &responseManaTrace{})
		if funded != tc.wantFunded {
			t.Errorf("%s: funded=%v, want %v", tc.name, funded, tc.wantFunded)
		}
		if got := gs.Seats[3].Life; got != tc.wantLife || gs.Seats[3].Lost {
			t.Errorf("%s: life %d (lost=%v), want %d", tc.name, got, gs.Seats[3].Lost, tc.wantLife)
		}
		if city.Tapped != tc.cityTapped {
			t.Errorf("%s: City of Brass tapped=%v, want %v", tc.name, city.Tapped, tc.cityTapped)
		}
	}
}

const painLandRows = `{"name": "Mountain", "oracle_text": "({T}: Add {R}.)", "type_line": "Basic Land — Mountain", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Mountain", "abilities": [], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "City of Brass", "oracle_text": "Whenever this land becomes tapped, it deals 1 damage to you.\n{T}: Add one mana of any color.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "City of Brass", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "becomes_tapped", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "you", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this land becomes tapped, it deals 1 damage to you"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 1}, "timing_restriction": null, "raw": "{t}: add one mana of any color"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
