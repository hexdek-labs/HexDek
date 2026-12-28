package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Every {X} in a mana cost has the same value (CR 107.3i): Hangarback
// Walker's {X}{X} with X=3 costs six. The caster used to pay X once, so six
// mana bought a 6-counter Hangarback. Real rows, CastSpell, four seats; the
// stub hat takes the largest X the mana allows.
func TestXXCost_PaysEveryX(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(xxCostRows))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, cost   string
		mana, wantX  int
		wantPoolLeft int
	}{
		{"Hangarback Walker", "{X}{X}", 6, 3, 0},
		{"Hangarback Walker", "{X}{X}", 7, 3, 1},
		{"Endless One", "{X}", 4, 4, 0},
	}
	for _, tc := range cases {
		ast, ok := corpus.Get(tc.name)
		if !ok {
			t.Fatalf("no row for %s", tc.name)
		}
		gs := NewGameState(4, rand.New(rand.NewSource(13)), nil)
		gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 4, "main", "precombat_main"
		for i := range gs.Seats {
			gs.Seats[i].Hat = &GreedyHatStub{}
			gs.Seats[i].Life = 40
		}
		c := &Card{Name: tc.name, AST: ast, Owner: 0, Types: []string{"artifact", "creature"}, ManaCostString: tc.cost}
		gs.Seats[0].Hand = append(gs.Seats[0].Hand, c)
		AddMana(gs, gs.Seats[0], "C", tc.mana, "probe")
		if err := CastSpell(gs, 0, c, nil); err != nil {
			t.Fatalf("%s with %d mana: %v", tc.name, tc.mana, err)
		}
		var perm *Permanent
		for _, p := range gs.Seats[0].Battlefield {
			if p.Card == c {
				perm = p
			}
		}
		if perm == nil {
			t.Fatalf("%s did not enter", tc.name)
		}
		if got := perm.Counters["+1/+1"]; got != tc.wantX {
			t.Errorf("%s %s with %d mana: entered with %d counters, want X=%d", tc.name, tc.cost, tc.mana, got, tc.wantX)
		}
		if got := gs.Seats[0].ManaPool; got != tc.wantPoolLeft {
			t.Errorf("%s %s with %d mana: %d mana left, want %d", tc.name, tc.cost, tc.mana, got, tc.wantPoolLeft)
		}
	}
}

const xxCostRows = `{"name": "Hangarback Walker", "oracle_text": "This creature enters with X +1/+1 counters on it.\nWhen this creature dies, create a 1/1 colorless Thopter artifact creature token with flying for each +1/+1 counter on this creature.\n{1}, {T}: Put a +1/+1 counter on this creature.", "type_line": "Artifact Creature — Construct", "mana_cost": "{X}{X}", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Hangarback Walker", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "etb_with_counters", "args": ["x", "+1/+1"], "layer": null}, "raw": "this creature enters with x +1/+1 counters on it"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "die", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [1, 1], "types": ["thopter"], "color": ["colorless"], "keywords": ["flying"], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature dies, create a 1/1 colorless thopter artifact creature token with flying for each +1/+1 counter on this creature"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{1}, {t}: put a +1/+1 counter on this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Endless One", "oracle_text": "This creature enters with X +1/+1 counters on it.", "type_line": "Creature — Eldrazi", "mana_cost": "{X}", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Endless One", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "etb_with_counters", "args": ["x", "+1/+1"], "layer": null}, "raw": "this creature enters with x +1/+1 counters on it"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
