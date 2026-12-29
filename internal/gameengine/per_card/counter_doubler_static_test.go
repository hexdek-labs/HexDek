package per_card

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// "If one or more +1/+1 counters would be put on a creature [you control],
// twice that many ... instead" (CR 614.1a, 122.1g) registers from the
// card's own static, not from a list of names: Corpsejack Menace doubled
// nothing. Primal Vigor, which also has a named registration, still
// doubles exactly once and keeps its token arm. Real rows, CastSpell with
// the registered handlers, four seats.
func TestCounterDoubler_RegistersFromTheStatic(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(counterDoublerRows))
	if err != nil {
		t.Fatal(err)
	}
	card := func(n string, owner int, types []string, cost string, cmc int) *gameengine.Card {
		ast, _ := corpus.Get(n)
		return &gameengine.Card{Name: n, AST: ast, Owner: owner, Types: types, ManaCostString: cost, CMC: cmc}
	}
	for _, tc := range []struct {
		doubler    string
		types      []string
		cost       string
		cmc        int
		mine, opps int // counters from one Battlegrowth on my / an opponent's Bears
	}{
		{"Corpsejack Menace", []string{"creature", "fungus"}, "{3}{B}{G}", 5, 2, 1},
		{"Primal Vigor", []string{"enchantment"}, "{4}{G}", 5, 2, 2},
	} {
		gs := gameengine.NewGameState(4, rand.New(rand.NewSource(43)), nil)
		gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 8, "main", "precombat_main"
		bears := func(seat int) *gameengine.Permanent {
			c := card("Grizzly Bears", seat, []string{"creature", "bear"}, "{1}{G}", 2)
			c.BasePower, c.BaseToughness = 2, 2
			p := &gameengine.Permanent{Card: c, Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
			gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
			return p
		}
		mine, theirs := bears(0), bears(1)
		d := card(tc.doubler, 0, tc.types, tc.cost, tc.cmc)
		if tc.doubler == "Corpsejack Menace" {
			d.BasePower, d.BaseToughness = 4, 4
		}
		gs.Seats[0].Hand = append(gs.Seats[0].Hand, d)
		gameengine.AddMana(gs, gs.Seats[0], "G", tc.cmc-1, "probe")
		gameengine.AddMana(gs, gs.Seats[0], "B", 1, "probe")
		if err := gameengine.CastSpell(gs, 0, d, nil); err != nil {
			t.Fatalf("%s: %v", tc.doubler, err)
		}
		gameengine.DrainStack(gs)
		for _, target := range []*gameengine.Permanent{mine, theirs} {
			bg := card("Battlegrowth", 0, []string{"instant"}, "{G}", 1)
			gs.Seats[0].Hand = append(gs.Seats[0].Hand, bg)
			gameengine.AddMana(gs, gs.Seats[0], "G", 1, "probe")
			if err := gameengine.CastSpell(gs, 0, bg, []gameengine.Target{{Kind: gameengine.TargetKindPermanent, Permanent: target, Seat: target.Controller}}); err != nil {
				t.Fatalf("Battlegrowth: %v", err)
			}
			gameengine.DrainStack(gs)
		}
		if got := mine.Counters["+1/+1"]; got != tc.mine {
			t.Errorf("%s: Battlegrowth on my Bears put %d +1/+1 counters, want %d", tc.doubler, got, tc.mine)
		}
		if got := theirs.Counters["+1/+1"]; got != tc.opps {
			t.Errorf("%s: Battlegrowth on an opponent's Bears put %d +1/+1 counters, want %d", tc.doubler, got, tc.opps)
		}
		if tc.doubler == "Primal Vigor" {
			if n, _ := gameengine.FireCreateTokenEvent(gs, 2, 1, nil); n != 2 {
				t.Errorf("Primal Vigor: one token became %d, want 2", n)
			}
		}
	}
}

const counterDoublerRows = `{"name": "Grizzly Bears", "oracle_text": "", "type_line": "Creature — Bear", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Grizzly Bears", "abilities": [], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Branching Evolution", "oracle_text": "If one or more +1/+1 counters would be put on a creature you control, twice that many +1/+1 counters are put on that creature instead.", "type_line": "Enchantment", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Branching Evolution", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "counter_replacement_double", "args": ["+1/+1", "a creature you control", "+1/+1", "that creature"], "layer": null}, "raw": "if one or more +1/+1 counters would be put on a creature you control, twice that many +1/+1 counters are put on that creature instead"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Battlegrowth", "oracle_text": "Put a +1/+1 counter on target creature.", "type_line": "Instant", "mana_cost": "{G}", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Battlegrowth", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "put a +1/+1 counter on target creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Primal Vigor", "oracle_text": "If one or more tokens would be created, twice that many of those tokens are created instead.\nIf one or more +1/+1 counters would be put on a creature, twice that many +1/+1 counters are put on that creature instead.", "type_line": "Enchantment", "mana_cost": "{4}{G}", "cmc": 5.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Primal Vigor", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "replacement_static", "args": ["if one or more tokens would be created"], "layer": null}, "raw": "if one or more tokens would be created, twice that many of those tokens are created instead"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "counter_replacement_double", "args": ["+1/+1", "a creature", "+1/+1", "that creature"], "layer": null}, "raw": "if one or more +1/+1 counters would be put on a creature, twice that many +1/+1 counters are put on that creature instead"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Corpsejack Menace", "oracle_text": "If one or more +1/+1 counters would be put on a creature you control, twice that many +1/+1 counters are put on it instead.", "type_line": "Creature — Fungus", "mana_cost": "{2}{B}{G}", "cmc": 4.0, "colors": ["B", "G"], "ast": {"__ast_type__": "CardAST", "name": "Corpsejack Menace", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "counter_replacement_double", "args": ["+1/+1", "a creature you control", "+1/+1", "it"], "layer": null}, "raw": "if one or more +1/+1 counters would be put on a creature you control, twice that many +1/+1 counters are put on it instead"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
