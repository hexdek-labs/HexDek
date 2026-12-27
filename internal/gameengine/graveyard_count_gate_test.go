package gameengine

import (
	"math/rand"
	"reflect"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "N or more [<type>] cards / mana values among cards in your graveyard"
// gates (graveyard_count_gate.go), on the Condition nodes of verbatim prod
// ast_dataset.jsonl rows. 4 seats; the source is on seat 1, and the other
// seats' graveyards are stuffed so only the controller's yard may count.

// graveyardGateConditions collects every Condition in the card's AST whose
// text names a graveyard count.
func graveyardGateConditions(ast *gameast.CardAST) []*gameast.Condition {
	var out []*gameast.Condition
	seen := map[uintptr]bool{}
	condType := reflect.TypeOf(&gameast.Condition{})
	var walk func(v reflect.Value)
	walk = func(v reflect.Value) {
		switch v.Kind() {
		case reflect.Interface:
			if !v.IsNil() {
				walk(v.Elem())
			}
		case reflect.Ptr:
			if v.IsNil() || seen[v.Pointer()] {
				return
			}
			seen[v.Pointer()] = true
			if v.Type() == condType {
				c := v.Interface().(*gameast.Condition)
				if len(c.Args) > 0 {
					if s, ok := c.Args[0].(string); ok && strings.Contains(s, "in your graveyard") {
						out = append(out, c)
					}
				}
			}
			walk(v.Elem())
		case reflect.Struct:
			for i := 0; i < v.NumField(); i++ {
				if v.Type().Field(i).IsExported() {
					walk(v.Field(i))
				}
			}
		case reflect.Slice, reflect.Array:
			for i := 0; i < v.Len(); i++ {
				walk(v.Index(i))
			}
		}
	}
	walk(reflect.ValueOf(ast))
	return out
}

func graveyardGateYard(kind string, qualifying int) []*Card {
	var gy []*Card
	for i := 0; i < qualifying; i++ {
		switch kind {
		case "creature":
			gy = append(gy, &Card{Name: "Dead Bear", Owner: 1, Types: []string{"creature"}, TypeLine: "Creature — Bear", CMC: 2})
		case "land":
			gy = append(gy, &Card{Name: "Dead Forest", Owner: 1, Types: []string{"land"}, TypeLine: "Basic Land — Forest", CMC: 0})
		case "instsorc":
			gy = append(gy, &Card{Name: "Spent Bolt", Owner: 1, Types: []string{"instant"}, TypeLine: "Instant", CMC: 1})
		case "mv":
			gy = append(gy, &Card{Name: "Spent Spell", Owner: 1, Types: []string{"sorcery"}, TypeLine: "Sorcery", CMC: i})
		default:
			gy = append(gy, &Card{Name: "Spent Spell", Owner: 1, Types: []string{"sorcery"}, TypeLine: "Sorcery", CMC: 1})
		}
	}
	if kind == "land" {
		for i := 0; i < 6; i++ {
			gy = append(gy, &Card{Name: "Spent Spell", Owner: 1, Types: []string{"sorcery"}, TypeLine: "Sorcery", CMC: 1})
		}
	} else if kind != "cards" {
		// Cards that must not count: lands, and for "mana values" a pile
		// of repeats of a value already present.
		for i := 0; i < 6; i++ {
			gy = append(gy, &Card{Name: "Spent Land", Owner: 1, Types: []string{"land"}, TypeLine: "Land", CMC: 0})
		}
	}
	return gy
}

func TestGraveyardCountGate_CountsTheRightCards(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(graveyardCountGateRows)))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		kind string
		n    int
	}{
		{"Locked in the Cemetery", "cards", 5},
		{"Crypt Feaster", "cards", 7},
		{"Gixian Skullflayer", "creature", 3},
		{"Sanguine Spy", "mv", 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ast, ok := corpus.Get(tc.name)
			if !ok {
				t.Fatalf("fixture missing %q", tc.name)
			}
			conds := graveyardGateConditions(ast)
			if len(conds) == 0 {
				t.Fatalf("%s carries no graveyard-count Condition", tc.name)
			}
			for _, c := range conds {
				for _, want := range []bool{false, true} {
					gs := NewGameState(4, rand.New(rand.NewSource(36)), nil)
					for s := 0; s < 4; s++ {
						if s != 1 {
							gs.Seats[s].Graveyard = graveyardGateYard(tc.kind, tc.n+2)
						}
					}
					q := tc.n - 1
					if want {
						q = tc.n
					}
					gs.Seats[1].Graveyard = graveyardGateYard(tc.kind, q)
					src := addBattlefieldWithAST(gs, 1, tc.name, 2, 2, ast, "creature")
					if got := evalCondition(gs, src, c); got != want {
						t.Errorf("%q with %d qualifying cards (of %d) = %v, want %v",
							c.Args[0], q, len(gs.Seats[1].Graveyard), got, want)
					}
				}
			}
		})
	}
}

const graveyardCountGateRows = `
{"name": "Locked in the Cemetery", "oracle_text": "Enchant creature\nWhen this Aura enters, if there are five or more cards in your graveyard, tap enchanted creature.\nEnchanted creature doesn't untap during its controller's untap step.", "type_line": "Enchantment — Aura", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Locked in the Cemetery", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature", "args": [], "raw": "enchant creature"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["there are five or more cards in your graveyard"]}, "body": {"__ast_type__": "TapEffect", "kind": "tap", "target": {"__ast_type__": "Filter", "base": "enchanted_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this aura enters, if there are five or more cards in your graveyard, tap enchanted creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "aura_no_untap", "args": [{"__ast_type__": "Filter", "base": "enchanted_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "enchanted creature doesn't untap during its controller's untap step"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Crypt Feaster", "oracle_text": "Menace (This creature can't be blocked except by two or more creatures.)\nThreshold — Whenever this creature attacks, if there are seven or more cards in your graveyard, this creature gets +2/+0 until end of turn.", "type_line": "Creature — Zombie", "mana_cost": "{3}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Crypt Feaster", "abilities": [{"__ast_type__": "Keyword", "name": "menace", "args": [], "raw": "menace"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["threshold", "triggered", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["there are seven or more cards in your graveyard"]}, "body": {"__ast_type__": "Buff", "kind": "buff", "power": 2, "toughness": 0, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature attacks, if there are seven or more cards in your graveyard, this creature gets +2/+0 until end of turn"}], "layer": null}, "raw": "threshold - whenever this creature attacks, if there are seven or more cards in your graveyard, this creature gets +2/+0 until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Gixian Skullflayer", "oracle_text": "At the beginning of your upkeep, if there are three or more creature cards in your graveyard, put a +1/+1 counter on this creature.", "type_line": "Creature — Phyrexian Human Assassin", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Gixian Skullflayer", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["there are three or more creature cards in your graveyard"]}, "body": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, if there are three or more creature cards in your graveyard, put a +1/+1 counter on this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Sanguine Spy", "oracle_text": "Menace, lifelink\n{1}, Sacrifice another creature: Surveil 1. (Look at the top card of your library. You may put that card into your graveyard.)\nAt the beginning of your end step, if there are five or more mana values among cards in your graveyard, you may pay 2 life. If you do, draw a card.", "type_line": "Creature — Vampire Rogue", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Sanguine Spy", "abilities": [{"__ast_type__": "Keyword", "name": "menace", "args": [], "raw": "menace"}, {"__ast_type__": "Keyword", "name": "lifelink", "args": [], "raw": "lifelink"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "another", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Surveil", "kind": "surveil", "count": 1}, "timing_restriction": null, "raw": "{1}, sacrifice another creature: surveil 1"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["there are five or more mana values among cards in your graveyard"]}, "body": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}}, "else_body": null}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "did_prior_action", "args": []}, "body": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}]}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your end step, if there are five or more mana values among cards in your graveyard, you may pay 2 life. if you do, draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
