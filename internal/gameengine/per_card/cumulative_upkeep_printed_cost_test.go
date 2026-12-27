package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Cumulative upkeep ran only for a permanent carrying the
// "cumulative_upkeep_cost" flag, which only Tombstone Stairwell's handler
// sets: Prismatic Circle, Breath of Dreams, Gallowbraid and the other
// "Cumulative upkeep {N}" / "Cumulative upkeep—Pay N life" cards never got an
// age counter and never paid. The cost now comes from the parsed keyword.
// Verbatim prod rows, 4 seats, driven through the real upkeep step.
func TestCumulativeUpkeepPrintedCost(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(cumulativeUpkeepPrintedRows))
	if err != nil {
		t.Fatal(err)
	}
	onBattlefield := func(gs *gameengine.GameState, p *gameengine.Permanent) bool {
		for _, q := range gs.Seats[p.Controller].Battlefield {
			if q == p {
				return true
			}
		}
		return false
	}
	lands := func(gs *gameengine.GameState, seat, n int, name, sub string) []*gameengine.Permanent {
		var out []*gameengine.Permanent
		for i := 0; i < n; i++ {
			out = append(out, addPerm(gs, seat, name, "land", "basic", sub))
		}
		return out
	}
	tappedCount := func(ps []*gameengine.Permanent) int {
		n := 0
		for _, p := range ps {
			if p.Tapped {
				n++
			}
		}
		return n
	}
	setup := func(name, types string) (*gameengine.GameState, *gameengine.Permanent) {
		gs := newGame(t, 4)
		gs.Active = 2
		ast, ok := corpus.Get(name)
		if !ok {
			t.Fatalf("no row for %s", name)
		}
		p := addPerm(gs, 2, name, strings.Fields(types)...)
		p.Card.AST = ast
		return gs, p
	}
	upkeep := func(gs *gameengine.GameState) {
		gameengine.FirePhaseTriggers(gs, "beginning", "upkeep")
	}

	t.Run("Prismatic Circle {1} per age counter", func(t *testing.T) {
		gs, circle := setup("Prismatic Circle", "enchantment")
		islands := lands(gs, 2, 2, "Island", "island")
		upkeep(gs)
		if circle.Counters["age"] != 1 {
			t.Fatalf("age counters = %d after first upkeep, want 1", circle.Counters["age"])
		}
		if !onBattlefield(gs, circle) || tappedCount(islands) != 1 {
			t.Fatalf("first upkeep: on battlefield %v, %d Islands tapped; want paid with 1", onBattlefield(gs, circle), tappedCount(islands))
		}
		for _, l := range islands {
			l.Tapped = false
		}
		upkeep(gs)
		if !onBattlefield(gs, circle) || tappedCount(islands) != 2 {
			t.Fatalf("second upkeep: on battlefield %v, %d Islands tapped; want paid with 2", onBattlefield(gs, circle), tappedCount(islands))
		}
		for _, l := range islands {
			l.Tapped = false
		}
		upkeep(gs)
		if onBattlefield(gs, circle) {
			t.Fatalf("third upkeep owes {3} with two Islands; Prismatic Circle should be sacrificed")
		}
	})

	t.Run("Breath of Dreams {U} needs blue mana", func(t *testing.T) {
		gs, breath := setup("Breath of Dreams", "enchantment")
		mountains := lands(gs, 2, 3, "Mountain", "mountain")
		upkeep(gs)
		if onBattlefield(gs, breath) {
			t.Fatalf("Breath of Dreams paid {U} with only Mountains")
		}
		if tappedCount(mountains) != 0 {
			t.Errorf("an unpayable upkeep tapped %d Mountains", tappedCount(mountains))
		}

		gs, breath = setup("Breath of Dreams", "enchantment")
		lands(gs, 2, 2, "Mountain", "mountain")
		islands := lands(gs, 2, 1, "Island", "island")
		upkeep(gs)
		if !onBattlefield(gs, breath) || tappedCount(islands) != 1 {
			t.Fatalf("Breath of Dreams with an Island: on battlefield %v, Island tapped %v", onBattlefield(gs, breath), tappedCount(islands) == 1)
		}
	})

	t.Run("Gallowbraid pays 1 life per age counter", func(t *testing.T) {
		gs, gb := setup("Gallowbraid", "creature")
		life := gs.Seats[2].Life
		upkeep(gs)
		upkeep(gs)
		if !onBattlefield(gs, gb) {
			t.Fatalf("Gallowbraid sacrificed with %d life", gs.Seats[2].Life)
		}
		if got := life - gs.Seats[2].Life; got != 3 {
			t.Fatalf("two upkeeps cost %d life, want 1+2=3", got)
		}
		gs.Seats[2].Life = 3
		upkeep(gs) // owes 3 life at 3 life: sacrifice instead
		if onBattlefield(gs, gb) || gs.Seats[2].Life != 3 {
			t.Fatalf("owing 3 life at 3 life: on battlefield %v, life %d; want sacrificed at 3", onBattlefield(gs, gb), gs.Seats[2].Life)
		}
	})

	t.Run("Mystic Remora keeps its own handler", func(t *testing.T) {
		gs, remora := setup("Mystic Remora", "enchantment")
		lands(gs, 2, 2, "Island", "island")
		upkeep(gs)
		if remora.Counters["age"] != 1 {
			t.Fatalf("Mystic Remora got %d age counters in one upkeep, want 1", remora.Counters["age"])
		}
	})

	t.Run("not on another player's upkeep", func(t *testing.T) {
		gs, circle := setup("Prismatic Circle", "enchantment")
		lands(gs, 2, 2, "Island", "island")
		gs.Active = 0
		upkeep(gs)
		if circle.Counters["age"] != 0 || !onBattlefield(gs, circle) {
			t.Fatalf("Prismatic Circle aged on seat 0's upkeep")
		}
	})
}

const cumulativeUpkeepPrintedRows = `{"name": "Prismatic Circle", "oracle_text": "Cumulative upkeep {1} (At the beginning of your upkeep, put an age counter on this permanent, then sacrifice it unless you pay its upkeep cost for each age counter on it.)\nAs this enchantment enters, choose a color.\n{1}: The next time a source of your choice of the chosen color would deal damage to you this turn, prevent that damage.", "type_line": "Enchantment", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Prismatic Circle", "abilities": [{"__ast_type__": "Keyword", "name": "cumulative upkeep", "args": ["{1}"], "raw": "cumulative upkeep {1}"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose_color_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as this enchantment enters, choose a color"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Replacement", "kind": "replacement", "trigger_event": "would_deal_damage_by_chosen_color", "replacement": {"__ast_type__": "Prevent", "kind": "prevent", "amount": "all", "damage_filter": {"__ast_type__": "Filter", "base": "you", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}}, "timing_restriction": null, "raw": "{1}: the next time a source of your choice of the chosen color would deal damage to you this turn, prevent that damage"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Breath of Dreams", "oracle_text": "Cumulative upkeep {U} (At the beginning of your upkeep, put an age counter on this permanent, then sacrifice it unless you pay its upkeep cost for each age counter on it.)\nGreen creatures have \"Cumulative upkeep {1}.\"", "type_line": "Enchantment", "mana_cost": "{2}{U}{U}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Breath of Dreams", "abilities": [{"__ast_type__": "Keyword", "name": "cumulative upkeep", "args": ["{u}"], "raw": "cumulative upkeep {u}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "group_quoted_ability_grant", "args": ["cumulative upkeep {1}", [{"__ast_type__": "Keyword", "name": "cumulative upkeep", "args": ["{1}"], "raw": "cumulative upkeep {1}"}], {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["tribe:green"]}], "layer": null}, "raw": "green creatures have \"cumulative upkeep {1}.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Gallowbraid", "oracle_text": "Trample\nCumulative upkeep—Pay 1 life. (At the beginning of your upkeep, put an age counter on this permanent, then sacrifice it unless you pay its upkeep cost for each age counter on it.)", "type_line": "Legendary Creature — Phyrexian Horror", "mana_cost": "{3}{B}{B}", "cmc": 5.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Gallowbraid", "abilities": [{"__ast_type__": "Keyword", "name": "trample", "args": [], "raw": "trample"}, {"__ast_type__": "Keyword", "name": "cumulative upkeep-pay", "args": [1], "raw": "cumulative upkeep-pay 1 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Tombstone Stairwell", "oracle_text": "Cumulative upkeep {1}{B} (At the beginning of your upkeep, put an age counter on this permanent, then sacrifice it unless you pay its upkeep cost for each age counter on it.)\nAt the beginning of each upkeep, if this enchantment is on the battlefield, each player creates a 2/2 black Zombie creature token with haste named Tombspawn for each creature card in their graveyard.\nAt the beginning of each end step and when this enchantment leaves the battlefield, destroy all tokens created with this enchantment. They can't be regenerated.", "type_line": "World Enchantment", "mana_cost": "{2}{B}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Tombstone Stairwell", "abilities": [{"__ast_type__": "Keyword", "name": "cumulative upkeep", "args": ["{1}{b}"], "raw": "cumulative upkeep {1}{b}"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["this enchantment is on the battlefield"]}, "body": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [2, 2], "types": ["black zombie"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each upkeep, if this enchantment is on the battlefield, each player creates a 2/2 black zombie creature token with haste named tombspawn for each creature card in their graveyard"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "orphaned_conjunction", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each end step and"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "type_leaves_battlefield", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "token", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when this enchantment leaves the battlefield, destroy all tokens created with this enchantment"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "no_regen_tail", "args": [], "layer": null}, "raw": "they can't be regenerated"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mystic Remora", "oracle_text": "Cumulative upkeep {1} (At the beginning of your upkeep, put an age counter on this permanent, then sacrifice it unless you pay its upkeep cost for each age counter on it.)\nWhenever an opponent casts a noncreature spell, you may draw a card unless that player pays {4}.", "type_line": "Enchantment", "mana_cost": "{U}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Mystic Remora", "abilities": [{"__ast_type__": "Keyword", "name": "cumulative upkeep", "args": ["{1}"], "raw": "cumulative upkeep {1}"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Modification", "kind": "draw_unless_pay", "args": [4, "opponent"], "layer": null}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an opponent casts a noncreature spell, you may draw a card unless that player pays {4}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
