package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r6 g504 #1417: Grimgrin's attack trigger destroyed a creature but
// never "then put a +1/+1 counter on Grimgrin" — the exporter keeps only
// the Destroy. Row as exported by scripts/export_ast_dataset.py.
const grimgrinRow = `{"name": "Grimgrin, Corpse-Born", "oracle_text": "Grimgrin enters tapped and doesn't untap during your untap step.\nSacrifice another creature: Untap Grimgrin and put a +1/+1 counter on it.\nWhenever Grimgrin attacks, destroy target creature defending player controls, then put a +1/+1 counter on Grimgrin.", "type_line": "Legendary Creature \u2014 Zombie Warrior", "ast": {"__ast_type__": "CardAST", "name": "Grimgrin, Corpse-Born", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_enters_tapped", "args": [], "layer": null}, "raw": "~ enters tapped and doesn't untap during your untap step"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "another", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "UntapEffect", "kind": "untap", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "it", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "timing_restriction": null, "raw": "sacrifice another creature: untap ~ and put a +1/+1 counter on it"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever ~ attacks, destroy target creature defending player controls, then put a +1/+1 counter on ~"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestGrimgrin_AttackTriggerDestroysThenCounters(t *testing.T) {
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "combat", "declare_attackers"
	corpus, err := astload.LoadReader(strings.NewReader(grimgrinRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Grimgrin, Corpse-Born")
	if !ok {
		t.Fatal("row not loaded")
	}
	grim := addBattlefield(gs, 0, "Grimgrin, Corpse-Born", 5, 5, "creature", "zombie", "warrior")
	grim.Card.AST = ast
	victim := addBattlefield(gs, 1, "Victim", 2, 2, "creature")
	attackers := DeclareAttackers(gs, 0)
	if len(attackers) != 1 {
		t.Fatalf("%d attackers, want Grimgrin", len(attackers))
	}
	DrainStack(gs)
	if permanentOnBattlefield(gs, victim) {
		t.Fatal("Grimgrin's attack trigger did not destroy the defending player's creature")
	}
	if got := grim.Counters["+1/+1"]; got != 1 {
		t.Fatalf("Grimgrin has %d +1/+1 counters after its attack trigger, want 1", got)
	}
}
