package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r18 g1701: Ancient Bronze Dragon rolled its d20 five times (12, 3,
// 9, 12, 16) and never put a counter anywhere. roll_die reported no
// outcome, so its reflexive "When you do, put X +1/+1 counters on each of
// up to two target creatures, where X is the result" never fired, and X
// (and Ancient Silver Dragon's "draw cards equal to the result") had no
// value. Verbatim prod rows, 4 seats, the dragon's trigger resolved off
// the stack.
func TestDieResultAmounts(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(dieResultRows))
	if err != nil {
		t.Fatal(err)
	}
	setup := func(name string) (*GameState, *Permanent, []*Permanent) {
		gs := NewGameState(4, rand.New(rand.NewSource(1701)), nil)
		gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 26, "combat", "combat_damage"
		mk := func(seat int, n string) *Permanent {
			c := &Card{Name: n, Owner: seat, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2}
			if ast, ok := corpus.Get(n); ok {
				c.AST = ast
			}
			p := &Permanent{Card: c, Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(),
				Counters: map[string]int{}, Flags: map[string]int{}}
			gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
			return p
		}
		src := mk(0, name)
		others := []*Permanent{mk(0, "Own Bear"), mk(1, "Opp Bear A"), mk(2, "Opp Bear B"), mk(3, "Opp Bear C")}
		for s := range gs.Seats {
			for i := 0; i < 30; i++ {
				gs.Seats[s].Library = append(gs.Seats[s].Library, &Card{Name: "lib", Owner: s})
			}
		}
		return gs, src, others
	}
	lastRoll := func(gs *GameState) int {
		r := 0
		for _, e := range gs.EventLog {
			if e.Kind == "roll_die" {
				r = e.Amount
			}
		}
		return r
	}
	trigger := func(name string) *gameast.Triggered {
		ast, _ := corpus.Get(name)
		return ast.Abilities[1].(*gameast.Triggered)
	}

	// Ancient Bronze Dragon: the reflexive trigger fires and puts X =
	// the roll on each of up to two creatures.
	gs, src, others := setup("Ancient Bronze Dragon")
	PushTriggeredAbilityNode(gs, src, trigger("Ancient Bronze Dragon"))
	DrainStack(gs)
	roll := lastRoll(gs)
	if roll == 0 {
		t.Fatal("Ancient Bronze Dragon: no d20 was rolled")
	}
	hit := 0
	for _, p := range append([]*Permanent{src}, others...) {
		switch n := p.Counters["+1/+1"]; n {
		case 0:
		case roll:
			hit++
		default:
			t.Errorf("Ancient Bronze Dragon: %s got %d counters, want the roll %d", p.Card.Name, n, roll)
		}
	}
	if hit < 1 || hit > 2 {
		t.Errorf("Ancient Bronze Dragon: %d creatures got %d counters after rolling %d, want 1-2", hit, roll, roll)
	}

	// Ancient Silver Dragon: draw cards equal to the result.
	gs, src, _ = setup("Ancient Silver Dragon")
	PushTriggeredAbilityNode(gs, src, trigger("Ancient Silver Dragon"))
	DrainStack(gs)
	if roll := lastRoll(gs); roll == 0 || len(gs.Seats[0].Hand) != roll {
		t.Errorf("Ancient Silver Dragon: hand %d after rolling %d, want %d", len(gs.Seats[0].Hand), roll, roll)
	}
}

const dieResultRows = `{"name": "Vexing Puzzlebox", "oracle_text": "Whenever you roll one or more dice, put a number of charge counters on this artifact equal to the result.\n{T}: Add one mana of any color. Roll a d20.\n{T}, Remove 100 charge counters from this artifact: Search your library for an artifact card, put that card onto the battlefield, then shuffle.", "type_line": "Artifact", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Vexing Puzzlebox", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "you_roll_dice", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": "var", "counter_kind": "charge", "target": {"__ast_type__": "Filter", "base": "this artifact", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you roll one or more dice, put a number of charge counters on this artifact equal to the result"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 1}, "timing_restriction": null, "raw": "{t}: add one mana of any color"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "roll_die", "args": [20], "layer": null}], "layer": null}, "raw": "roll a d20"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["remove 100 charge counters from this artifact"]}, "effect": {"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "artifact_card", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "battlefield", "count": 1, "optional": false, "shuffle_after": true, "reveal": false, "rest": null}, "timing_restriction": null, "raw": "{t}, remove 100 charge counters from this artifact: search your library for an artifact card, put that card onto the battlefield, then shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ancient Bronze Dragon", "oracle_text": "Flying\nWhenever this creature deals combat damage to a player, roll a d20. When you do, put X +1/+1 counters on each of up to two target creatures, where X is the result.", "type_line": "Creature — Elder Dragon", "mana_cost": "{5}{G}{G}", "cmc": 7.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Ancient Bronze Dragon", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "combat_damage_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "roll_die", "args": [20], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature deals combat damage to a player, roll a d20"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "when_you_do", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": "x", "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "of", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when you do, put x +1/+1 counters on each of up to two target creatures, where x is the result"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ancient Silver Dragon", "oracle_text": "Flying\nWhenever this creature deals combat damage to a player, roll a d20. Draw cards equal to the result. You have no maximum hand size for the rest of the game.", "type_line": "Creature — Elder Dragon", "mana_cost": "{6}{U}{U}", "cmc": 8.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Ancient Silver Dragon", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "combat_damage_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "roll_die", "args": [20], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature deals combat damage to a player, roll a d20"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Draw", "kind": "draw", "count": "var", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "draw cards equal to the result"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "no_max_hand", "args": [], "layer": null}, "raw": "you have no maximum hand size for the rest of the game"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
