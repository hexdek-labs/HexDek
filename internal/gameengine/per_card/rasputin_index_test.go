package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Rasputin Dreamweaver's handler numbered its two activated abilities 0
// and 1, but in the AST index 0 is the enters-with-counters Static: the
// mana ability is 1 and the prevention ability is 2. Activating the mana
// ability ran the prevention branch, and the prevention ability hit the
// default arm. Row is the prod ast_dataset.jsonl line verbatim (export
// 2026-10-16).
const rasputinRow = `{"name": "Rasputin Dreamweaver", "oracle_text": "Rasputin enters with seven dream counters on it.\nRemove a dream counter from Rasputin: Add {C}.\nRemove a dream counter from Rasputin: Prevent the next 1 damage that would be dealt to Rasputin this turn.\nAt the beginning of your upkeep, if Rasputin started the turn untapped, put a dream counter on it.\nRasputin can't have more than seven dream counters on it.", "type_line": "Legendary Creature — Human Wizard", "mana_cost": "{4}{W}{U}", "cmc": 6.0, "colors": ["U", "W"], "ast": {"__ast_type__": "CardAST", "name": "Rasputin Dreamweaver", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["rasputin enters with seven dream counters on it"], "layer": null}], "layer": null}, "raw": "rasputin enters with seven dream counters on it"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["remove a dream counter from rasputin"]}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "remove a dream counter from rasputin: add {c}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["remove a dream counter from rasputin"]}, "effect": {"__ast_type__": "Prevent", "kind": "prevent", "amount": 1, "damage_filter": {"__ast_type__": "Filter", "base": "rasputin", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "timing_restriction": null, "raw": "remove a dream counter from rasputin: prevent the next 1 damage that would be dealt to rasputin this turn"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["rasputin started the turn untapped"]}, "body": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "dream", "target": {"__ast_type__": "Filter", "base": "it", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, if rasputin started the turn untapped, put a dream counter on it"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["rasputin can't have more than seven dream counters on it"], "layer": null}], "layer": null}, "raw": "rasputin can't have more than seven dream counters on it"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func rasputinSetup(t *testing.T) (*gameengine.GameState, *gameengine.Permanent, map[string]int) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(rasputinRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get("Rasputin Dreamweaver")
	if !ok {
		t.Fatal("fixture missing")
	}
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "precombat_main", ""
	p := addPerm(gs, 0, "Rasputin Dreamweaver", "creature", "legendary")
	p.Card.AST = ast
	p.Card.BasePower, p.Card.BaseToughness = 4, 1
	p.Counters["dream"] = 7
	idx := map[string]int{}
	for i, ab := range ast.Abilities {
		if a, ok := ab.(*gameast.Activated); ok {
			switch {
			case strings.Contains(a.Raw, "add {c}"):
				idx["mana"] = i
			case strings.Contains(a.Raw, "prevent"):
				idx["prevent"] = i
			}
		}
	}
	if len(idx) != 2 {
		t.Fatalf("abilities not found: %v", idx)
	}
	return gs, p, idx
}

func TestRasputin_ManaAbilityAddsColorless(t *testing.T) {
	gs, p, idx := rasputinSetup(t)
	before := gs.Seats[0].ManaPool
	shields := len(gs.PreventionShields)
	if err := gameengine.ActivateAbility(gs, 0, p, idx["mana"], nil); err != nil {
		t.Fatalf("activate mana ability: %v", err)
	}
	gameengine.DrainStack(gs)
	if got := gs.Seats[0].ManaPool - before; got != 1 {
		t.Errorf("mana ability added %d mana, want 1", got)
	}
	if len(gs.PreventionShields) != shields {
		t.Errorf("mana ability created a prevention shield")
	}
	if p.Counters["dream"] != 6 {
		t.Errorf("dream counters = %d, want 6 (one removed as the cost)", p.Counters["dream"])
	}
}

func TestRasputin_PreventionAbilityShieldsRasputin(t *testing.T) {
	gs, p, idx := rasputinSetup(t)
	before := gs.Seats[0].ManaPool
	if err := gameengine.ActivateAbility(gs, 0, p, idx["prevent"], nil); err != nil {
		t.Fatalf("activate prevention ability: %v", err)
	}
	gameengine.DrainStack(gs)
	found := false
	for _, sh := range gs.PreventionShields {
		if sh.TargetPerm == p && sh.Amount == 1 {
			found = true
		}
	}
	if !found {
		t.Errorf("no 1-damage prevention shield on Rasputin")
	}
	if gs.Seats[0].ManaPool != before {
		t.Errorf("prevention ability added mana")
	}
	if p.Counters["dream"] != 6 {
		t.Errorf("dream counters = %d, want 6 (one removed as the cost)", p.Counters["dream"])
	}
}
