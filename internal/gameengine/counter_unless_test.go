package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Counter target spell unless its controller pays {N}" (Mana Leak's
// wording on ~90 cards): the exporter wrote the CounterSpell with no
// unless cost, so the spell was countered outright even when its
// controller could pay. astload counter_unless.go reads the cost back.
// 4 seats; verbatim prod ast_dataset.jsonl rows.

func counterUnlessRun(t *testing.T, name string, x, oppMana int) (gs *GameState, victim *Card) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(counterUnlessRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get(name)
	if ast == nil {
		t.Fatalf("no AST for %s", name)
	}
	gs = NewGameState(4, rand.New(rand.NewSource(103)), nil)
	gs.Turn, gs.Active = 5, 2
	gs.Phase, gs.Step = "main", "precombat_main"
	for i := range gs.Seats {
		gs.Seats[i].Library = []*Card{{Name: "Library Card", Owner: i}, {Name: "Library Card", Owner: i}}
	}
	victim = &Card{Name: "Victim Bear", Owner: 2, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2, CMC: 2}
	gs.Stack = append(gs.Stack, &StackItem{ID: 1, Controller: 2, Card: victim})
	gs.Seats[2].ManaPool = oppMana
	if counterUnlessSeatHat != nil {
		gs.Seats[2].Hat = counterUnlessSeatHat
	}
	spell := &Card{Name: name, AST: ast, Owner: 0, Types: []string{"instant"}, CMC: 2}
	gs.Stack = append(gs.Stack, &StackItem{ID: 2, Controller: 0, Card: spell, ChosenX: x, Effect: collectSpellEffect(spell)})
	DrainStack(gs)
	return gs, victim
}

// counterUnlessSeatHat, when set, is the victim controller's Hat.
var counterUnlessSeatHat Hat

func victimResolved(gs *GameState, victim *Card) bool {
	for _, p := range gs.Seats[2].Battlefield {
		if p.Card == victim {
			return true
		}
	}
	return false
}

func TestCounterUnless_ControllerPays(t *testing.T) {
	cases := []struct {
		name string
		x    int
		cost int
	}{
		{"Sage's Dousing", 0, 3},
		{"No More Lies", 0, 3},
		{"Divert Disaster", 0, 2},
		{"Syncopate", 2, 2},
		{"Mindswipe", 3, 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gs, victim := counterUnlessRun(t, tc.name, tc.x, 5)
			if !victimResolved(gs, victim) {
				t.Fatalf("%s countered the spell although its controller could pay %d", tc.name, tc.cost)
			}
			if gs.Seats[2].ManaPool != 5-tc.cost {
				t.Errorf("controller's mana %d after paying, want %d", gs.Seats[2].ManaPool, 5-tc.cost)
			}
			gs, victim = counterUnlessRun(t, tc.name, tc.x, tc.cost-1)
			if victimResolved(gs, victim) {
				t.Errorf("%s: the spell resolved although its controller could not pay %d", tc.name, tc.cost)
			}
		})
	}
}

// "Unless its controller pays {X}" with X = 0 counters nothing.
func TestCounterUnless_XZeroIsPaid(t *testing.T) {
	gs, victim := counterUnlessRun(t, "Syncopate", 0, 0)
	if !victimResolved(gs, victim) {
		t.Errorf("Syncopate with X=0 countered the spell")
	}
}

const counterUnlessRows = `
{"name": "Sage's Dousing", "oracle_text": "Counter target spell unless its controller pays {3}. If you control a Wizard, draw a card.", "type_line": "Kindred Instant — Wizard", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Sage's Dousing", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterSpell", "kind": "counter_spell", "target": {"__ast_type__": "Filter", "base": "spell", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "unless": null}], "layer": null}, "raw": "counter target spell unless its controller pays {3}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "controls_creature_subtype", "args": ["wizard"], "layer": null}, "draw a card"], "layer": null}, "raw": "if you control a wizard, draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "No More Lies", "oracle_text": "Counter target spell unless its controller pays {3}. If that spell is countered this way, exile it instead of putting it into its owner's graveyard.", "type_line": "Instant", "mana_cost": "{W}{U}", "cmc": 2.0, "colors": ["U", "W"], "ast": {"__ast_type__": "CardAST", "name": "No More Lies", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterSpell", "kind": "counter_spell", "target": {"__ast_type__": "Filter", "base": "spell", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "unless": null}], "layer": null}, "raw": "counter target spell unless its controller pays {3}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "replacement_static", "args": ["if that spell is countered this way, exile"], "layer": null}, "raw": "if that spell is countered this way, exile it instead of putting it into its owner's graveyard"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Divert Disaster", "oracle_text": "Counter target spell unless its controller pays {2}. If they do, you create a Lander token. (It's an artifact with \"{2}, {T}, Sacrifice this token: Search your library for a basic land card, put it onto the battlefield tapped, then shuffle.\")", "type_line": "Instant", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Divert Disaster", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterSpell", "kind": "counter_spell", "target": {"__ast_type__": "Filter", "base": "spell", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "unless": null}], "layer": null}, "raw": "counter target spell unless its controller pays {2}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "prev_action_response", "args": ["they", "affirm"], "layer": null}, "you create a lander token"], "layer": null}, "raw": "if they do, you create a lander token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Syncopate", "oracle_text": "Counter target spell unless its controller pays {X}. If that spell is countered this way, exile it instead of putting it into its owner's graveyard.", "type_line": "Instant", "mana_cost": "{X}{U}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Syncopate", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterSpell", "kind": "counter_spell", "target": {"__ast_type__": "Filter", "base": "spell", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "unless": null}], "layer": null}, "raw": "counter target spell unless its controller pays {x}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "replacement_static", "args": ["if that spell is countered this way, exile"], "layer": null}, "raw": "if that spell is countered this way, exile it instead of putting it into its owner's graveyard"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mindswipe", "oracle_text": "Counter target spell unless its controller pays {X}. Mindswipe deals X damage to that spell's controller.", "type_line": "Instant", "mana_cost": "{X}{U}{R}", "cmc": 2.0, "colors": ["R", "U"], "ast": {"__ast_type__": "CardAST", "name": "Mindswipe", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterSpell", "kind": "counter_spell", "target": {"__ast_type__": "Filter", "base": "spell", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "unless": null}], "layer": null}, "raw": "counter target spell unless its controller pays {x}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": "x", "target": {"__ast_type__": "Filter", "base": "that", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "layer": null}, "raw": "~ deals x damage to that spell's controller"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
