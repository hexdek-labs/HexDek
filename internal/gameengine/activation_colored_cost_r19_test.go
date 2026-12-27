package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r19 g1803 T5 #42: Wolfbitten Captive's "{1}{G}: +2/+2" resolved
// paid with Sol Ring's {C}{C}. The activation path paid the total from
// the pool colour-blind. Table over verbatim prod rows; 4 seats, the
// creature on seat 0.
func TestActivationColoredCostR19(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(activationColorR19Rows))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name     string
		idx      int
		pool     map[string]int
		wantOK   bool
		wantLeft map[string]int // pool after a successful activation
	}{
		{"Wolfbitten Captive // Krallenhorde Killer", 0, map[string]int{"C": 2}, false, nil},
		{"Wolfbitten Captive // Krallenhorde Killer", 0, map[string]int{"C": 2, "G": 1}, true, map[string]int{"C": 1}},
		{"Shivan Dragon", 1, map[string]int{"U": 3}, false, nil},
		{"Shivan Dragon", 1, map[string]int{"U": 1, "R": 1}, true, map[string]int{"U": 1}},
	}
	for _, tc := range cases {
		gs := NewGameState(4, rand.New(rand.NewSource(19)), nil)
		gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 5, "main", "precombat_main"
		ast, ok := corpus.Get(tc.name)
		if !ok {
			t.Fatalf("no row %q", tc.name)
		}
		p := &Permanent{Card: &Card{Name: tc.name, AST: ast, Owner: 0, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2},
			Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, p)
		for c, n := range tc.pool {
			AddMana(gs, gs.Seats[0], c, n, "probe")
		}
		err := ActivateAbility(gs, 0, p, tc.idx, nil)
		pool := EnsureTypedPool(gs.Seats[0])
		got := map[string]int{"W": pool.W, "U": pool.U, "B": pool.B, "R": pool.R, "G": pool.G, "C": pool.C}
		if !tc.wantOK {
			if err == nil {
				t.Errorf("%s with %v: activated without the coloured mana its cost needs", tc.name, tc.pool)
			}
			for c, n := range tc.pool {
				if got[c] != n {
					t.Errorf("%s with %v: a refused activation spent mana (%s %d -> %d)", tc.name, tc.pool, c, n, got[c])
				}
			}
			continue
		}
		if err != nil {
			t.Errorf("%s with %v: %v", tc.name, tc.pool, err)
			continue
		}
		for c, n := range got {
			if tc.wantLeft[c] != n {
				t.Errorf("%s with %v: %s left %d, want %d", tc.name, tc.pool, c, n, tc.wantLeft[c])
			}
		}
	}
}

const activationColorR19Rows = `{"name": "Shivan Dragon", "oracle_text": "Flying\n{R}: This creature gets +1/+0 until end of turn.", "type_line": "Creature — Dragon", "mana_cost": "{4}{R}{R}", "cmc": 6.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Shivan Dragon", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Buff", "kind": "buff", "power": 1, "toughness": 0, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "timing_restriction": null, "raw": "{r}: this creature gets +1/+0 until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Wolfbitten Captive // Krallenhorde Killer", "oracle_text": "{1}{G}: This creature gets +2/+2 until end of turn. Activate only once each turn.\nAt the beginning of each upkeep, if no spells were cast last turn, transform this creature.\n{3}{G}: This creature gets +4/+4 until end of turn. Activate only once each turn.\nAt the beginning of each upkeep, if a player cast two or more spells last turn, transform this creature.", "type_line": "Creature — Human Werewolf // Creature — Werewolf", "mana_cost": "", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Wolfbitten Captive // Krallenhorde Killer", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Buff", "kind": "buff", "power": 2, "toughness": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "timing_restriction": "once_per_turn", "raw": "{1}{g}: this creature gets +2/+2 until end of turn"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "no_spells_cast_last_turn", "args": []}, "body": {"__ast_type__": "Modification", "kind": "transform_self", "args": [], "layer": null}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each upkeep, if no spells were cast last turn, transform this creature"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{3}", "generic": 3, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Buff", "kind": "buff", "power": 4, "toughness": 4, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "timing_restriction": "once_per_turn", "raw": "{3}{g}: this creature gets +4/+4 until end of turn"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "two_plus_spells_cast_last_turn", "args": []}, "body": {"__ast_type__": "Modification", "kind": "transform_self", "args": [], "layer": null}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each upkeep, if a player cast two or more spells last turn, transform this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
