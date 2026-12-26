package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r14 g1306 #1072 and r15: Starfield Mystic ("Whenever an enchantment
// you control is put into a graveyard from the battlefield, put a +1/+1
// counter on this creature") triggered on its own death in combat; it is a
// creature, and no enchantment had left. Verbatim prod row.
const starfieldMysticRow = `{"name": "Starfield Mystic", "oracle_text": "Enchantment spells you cast cost {1} less to cast.\nWhenever an enchantment you control is put into a graveyard from the battlefield, put a +1/+1 counter on this creature.", "type_line": "Creature — Human Cleric", "mana_cost": "{1}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Starfield Mystic", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "colored_cost_reduce", "args": ["enchantment", "{1}"], "layer": null}, "raw": "enchantment spells you cast cost {1} less to cast"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "ally_type_to_gy_from_bf", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an enchantment you control is put into a graveyard from the battlefield, put a +1/+1 counter on this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func starfieldGame(t *testing.T) (*GameState, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(starfieldMysticRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Starfield Mystic")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 36, 0, "main", "precombat_main"
	m := addBattlefield(gs, 0, "Starfield Mystic", 2, 2, "creature", "human", "cleric")
	m.Card.AST = ast
	m.Owner = 0
	return gs, m
}

func starfieldTriggered(gs *GameState) int {
	n := 0
	for _, e := range gs.EventLog {
		if e.Source == "Starfield Mystic" && (e.Kind == "trigger_push" || e.Kind == "stack_push" || e.Kind == "trigger_fires") {
			n++
		}
	}
	return n
}

func TestStarfieldMystic_OwnDeathDoesNotTrigger(t *testing.T) {
	gs, m := starfieldGame(t)
	DestroyPermanent(gs, m, nil)
	StateBasedActions(gs)
	DrainStack(gs)
	if n := starfieldTriggered(gs); n != 0 {
		t.Fatalf("Starfield Mystic triggered %d time(s) on its own death; it is not an enchantment", n)
	}
}

func TestStarfieldMystic_YourEnchantmentToGraveyardTriggers(t *testing.T) {
	gs, m := starfieldGame(t)
	ench := addBattlefield(gs, 0, "Brave the Sands", 0, 0, "enchantment")
	ench.Owner = 0
	oppEnch := addBattlefield(gs, 1, "Opposing Enchantment", 0, 0, "enchantment")
	oppEnch.Owner = 1
	oppEnch.Card.Owner = 1
	DestroyPermanent(gs, oppEnch, nil)
	DrainStack(gs)
	if got := m.Counters["+1/+1"]; got != 0 {
		t.Fatalf("an opponent's enchantment gave Starfield Mystic %d counter(s)", got)
	}
	DestroyPermanent(gs, ench, nil)
	DrainStack(gs)
	if got := m.Counters["+1/+1"]; got != 1 {
		t.Fatalf("Starfield Mystic has %d +1/+1 counters after its controller's enchantment went to the graveyard, want 1", got)
	}
}
