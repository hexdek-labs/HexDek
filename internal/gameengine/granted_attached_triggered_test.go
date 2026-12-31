package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "Enchanted creature has '<triggered ability>'" (granted_group_activated.go
// attached grants): the quoted trigger was text nothing dispatched (other
// than the attack / combat damage / untap forms). Candidate re-export rows
// (the parsed ability rides as the third arg), 4 seats.
func attachedTrigSetup(t *testing.T, name string, hostSeat int) (*GameState, *Permanent, *Permanent) {
	t.Helper()
	gs, _ := groupGrantGame(t)
	c, err := astload.LoadReader(strings.NewReader(attachedTrigRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	host := addBattlefieldWithAST(gs, hostSeat, "Bear", 2, 2, &gameast.CardAST{Name: "Bear"}, "creature")
	aura := addBattlefieldWithAST(gs, 0, name, 0, 0, ast, "enchantment", "aura")
	aura.AttachedTo = host
	StateBasedActions(gs)
	return gs, host, aura
}

func TestAttachedTrigger_ClawingTorment(t *testing.T) {
	// On an opponent's creature: its controller loses 1 at their upkeep.
	gs, _, _ := attachedTrigSetup(t, "Clawing Torment", 2)
	gs.Active, gs.Phase, gs.Step = 2, "beginning", "upkeep"
	FirePhaseTriggers(gs, "beginning", "upkeep")
	DrainStack(gs)
	if got := gs.Seats[2].Life; got != 39 {
		t.Fatalf("enchanted creature's controller at %d life after their upkeep, want 39", got)
	}
	if gs.Seats[0].Life != 40 {
		t.Errorf("the Aura's controller lost life: %d", gs.Seats[0].Life)
	}
}

func TestAttachedTrigger_Sunbond(t *testing.T) {
	// "Whenever you gain life, put that many +1/+1 counters on this
	// creature."
	gs, host, aura := attachedTrigSetup(t, "Sunbond", 0)
	GainLife(gs, 0, 3, "test")
	DrainStack(gs)
	if got := host.Counters["+1/+1"]; got != 3 {
		t.Fatalf("enchanted creature has %d +1/+1 counters after gaining 3, want 3", got)
	}
	// Off the creature, the ability is gone.
	aura.AttachedTo = nil
	StateBasedActions(gs)
	GainLife(gs, 0, 2, "test")
	DrainStack(gs)
	if got := host.Counters["+1/+1"]; got != 3 {
		t.Errorf("counters %d after the Aura left it, want 3", got)
	}
}

const attachedTrigRows = `{"name": "Clawing Torment", "oracle_text": "Enchant artifact or creature\nAs long as enchanted permanent is a creature, it gets -1/-1 and can't block.\nEnchanted permanent has \"At the beginning of your upkeep, you lose 1 life.\"", "type_line": "Enchantment — Aura", "mana_cost": "{B}", "cmc": 1.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Clawing Torment", "abilities": [{"__ast_type__": "Keyword", "name": "enchant artifact or creature", "args": [], "raw": "enchant artifact or creature"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as enchanted permanent is a creature, it gets -1/-1 and can't block"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as enchanted permanent is a creature, it gets -1/-1 and can't block"], "layer": null}, "raw": "as long as enchanted permanent is a creature, it gets -1/-1 and can't block"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "aura_inline_ability", "args": ["at the beginning of your upkeep, you lose 1 life.", {"__ast_type__": "Filter", "base": "enchanted_permanent", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, you lose 1 life"}], "layer": null}, "raw": "enchanted permanent has \"at the beginning of your upkeep, you lose 1 life.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Sunbond", "oracle_text": "Enchant creature\nEnchanted creature has \"Whenever you gain life, put that many +1/+1 counters on this creature.\"", "type_line": "Enchantment — Aura", "mana_cost": "{3}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Sunbond", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature", "args": [], "raw": "enchant creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "aura_inline_ability", "args": ["whenever you gain life, put that many +1/+1 counters on this creature.", {"__ast_type__": "Filter", "base": "enchanted_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "gain_life", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "counters_var_on_this", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you gain life, put that many +1/+1 counters on this creature"}], "layer": null}, "raw": "enchanted creature has \"whenever you gain life, put that many +1/+1 counters on this creature.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
