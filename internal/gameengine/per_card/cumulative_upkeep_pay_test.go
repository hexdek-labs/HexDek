package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r20 g1901 #973-#979 / g1903 #79-#84: Mystic Remora's cumulative
// upkeep demanded {1} at age 1 and the handler sacrificed it while its
// controller had 8 untapped mana sources (City of Brass in g1903). Only the
// floating pool was checked, and it is empty in the upkeep. The generic
// cumulative-upkeep path had the same check. Verbatim prod rows, 4 seats.
func TestCumulativeUpkeepPaysFromUntappedSources(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(cumulativeUpkeepRows))
	if err != nil {
		t.Fatal(err)
	}
	islands := func(gs *gameengine.GameState, seat, n int) []*gameengine.Permanent {
		var out []*gameengine.Permanent
		for i := 0; i < n; i++ {
			out = append(out, addPerm(gs, seat, "Island", "land", "basic", "island"))
		}
		return out
	}
	onBattlefield := func(gs *gameengine.GameState, p *gameengine.Permanent) bool {
		for _, q := range gs.Seats[p.Controller].Battlefield {
			if q == p {
				return true
			}
		}
		return false
	}

	// Mystic Remora (per_card handler), age 1, three untapped Islands.
	gs := newGame(t, 4)
	gs.Active = 3
	ast, _ := corpus.Get("Mystic Remora")
	remora := addPerm(gs, 3, "Mystic Remora", "enchantment")
	remora.Card.AST = ast
	lands := islands(gs, 3, 3)
	gameengine.FireCardTrigger(gs, "upkeep_controller", map[string]interface{}{"active_seat": 3})
	if !onBattlefield(gs, remora) {
		t.Errorf("Mystic Remora was sacrificed at age 1 with three untapped Islands")
	}
	tapped := 0
	for _, l := range lands {
		if l.Tapped {
			tapped++
		}
	}
	if tapped != 1 {
		t.Errorf("paying {1} tapped %d Islands, want 1", tapped)
	}

	// No sources at all: sacrificed.
	gs = newGame(t, 4)
	gs.Active = 3
	remora = addPerm(gs, 3, "Mystic Remora", "enchantment")
	remora.Card.AST = ast
	gameengine.FireCardTrigger(gs, "upkeep_controller", map[string]interface{}{"active_seat": 3})
	if onBattlefield(gs, remora) {
		t.Errorf("Mystic Remora survived an upkeep it could not pay")
	}

	// Generic cumulative upkeep ({1} per age counter), age 2, two Islands.
	gs = newGame(t, 4)
	gs.Active = 1
	ast, _ = corpus.Get("Prismatic Circle")
	circle := addPerm(gs, 1, "Prismatic Circle", "enchantment")
	circle.Card.AST = ast
	circle.Flags["cumulative_upkeep_cost"] = 1
	circle.Counters["age"] = 1
	islands(gs, 1, 2)
	gameengine.ApplyCumulativeUpkeep(gs, circle)
	if !onBattlefield(gs, circle) {
		t.Errorf("Prismatic Circle was sacrificed at age 2 with two untapped Islands")
	}
}

const cumulativeUpkeepRows = `{"name": "Prismatic Circle", "oracle_text": "Cumulative upkeep {1} (At the beginning of your upkeep, put an age counter on this permanent, then sacrifice it unless you pay its upkeep cost for each age counter on it.)\nAs this enchantment enters, choose a color.\n{1}: The next time a source of your choice of the chosen color would deal damage to you this turn, prevent that damage.", "type_line": "Enchantment", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Prismatic Circle", "abilities": [{"__ast_type__": "Keyword", "name": "cumulative upkeep", "args": ["{1}"], "raw": "cumulative upkeep {1}"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose_color_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as this enchantment enters, choose a color"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Replacement", "kind": "replacement", "trigger_event": "would_deal_damage_by_chosen_color", "replacement": {"__ast_type__": "Prevent", "kind": "prevent", "amount": "all", "damage_filter": {"__ast_type__": "Filter", "base": "you", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}}, "timing_restriction": null, "raw": "{1}: the next time a source of your choice of the chosen color would deal damage to you this turn, prevent that damage"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mystic Remora", "oracle_text": "Cumulative upkeep {1} (At the beginning of your upkeep, put an age counter on this permanent, then sacrifice it unless you pay its upkeep cost for each age counter on it.)\nWhenever an opponent casts a noncreature spell, you may draw a card unless that player pays {4}.", "type_line": "Enchantment", "mana_cost": "{U}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Mystic Remora", "abilities": [{"__ast_type__": "Keyword", "name": "cumulative upkeep", "args": ["{1}"], "raw": "cumulative upkeep {1}"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Modification", "kind": "draw_unless_pay", "args": [4, "opponent"], "layer": null}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an opponent casts a noncreature spell, you may draw a card unless that player pays {4}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
