package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Whenever this Equipment becomes unattached from a permanent, sacrifice
// that permanent." The event was aliased to an event nothing fires, so
// moving the Equipment (or losing it) never cost the creature. Rows are
// verbatim export entries; 4 seats.
const unattachRows = `
{"name": "Grafted Wargear", "oracle_text": "Equipped creature gets +3/+2.\nWhenever this Equipment becomes unattached from a permanent, sacrifice that permanent.\nEquip {0} ({0}: Attach to target creature you control. Equip only as a sorcery.)", "type_line": "Artifact — Equipment", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Grafted Wargear", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "equip_buff", "args": [3, 2, {"__ast_type__": "Filter", "base": "equipped_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "equipped creature gets +3/+2"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "equipment_attach_state_change", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "that_permanent", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "controller"}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this equipment becomes unattached from a permanent, sacrifice that permanent"}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{0}"], "raw": "equip {0}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Grafted Exoskeleton", "oracle_text": "Equipped creature gets +2/+2 and has infect. (It deals damage to creatures in the form of -1/-1 counters and to players in the form of poison counters.)\nWhenever this Equipment becomes unattached from a permanent, sacrifice that permanent.\nEquip {2}", "type_line": "Artifact — Equipment", "mana_cost": "{4}", "cmc": 4.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Grafted Exoskeleton", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "equip_buff_grant", "args": [2, 2, "infect", {"__ast_type__": "Filter", "base": "equipped_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "equipped creature gets +2/+2 and has infect"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "equipment_attach_state_change", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "that_permanent", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "controller"}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this equipment becomes unattached from a permanent, sacrifice that permanent"}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{2}"], "raw": "equip {2}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func unattachGame(t *testing.T, name string) (*GameState, *Permanent, *Permanent, *Permanent) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(unattachRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(113)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	gs.Seats[0].ManaPool = 10
	eq := addBattlefieldWithAST(gs, 0, name, 0, 0, ast, "artifact", "equipment")
	wurm := addBattlefield(gs, 0, "Craw Wurm", 6, 4, "creature")
	elves := addBattlefield(gs, 0, "Llanowar Elves", 1, 1, "creature")
	eq.AttachedTo = wurm
	return gs, eq, wurm, elves
}

func unattachOnBattlefield(gs *GameState, p *Permanent) bool {
	for _, q := range gs.Seats[p.Controller].Battlefield {
		if q == p {
			return true
		}
	}
	return false
}

func TestBecomesUnattached_ExoskeletonReequip(t *testing.T) {
	gs, eq, wurm, elves := unattachGame(t, "Grafted Exoskeleton")
	if !ActivateEquip(gs, 0, eq, elves) {
		t.Fatal("equip refused")
	}
	DrainStack(gs)
	if unattachOnBattlefield(gs, wurm) {
		t.Fatal("moving Grafted Exoskeleton off Craw Wurm sacrifices Craw Wurm")
	}
	if !unattachOnBattlefield(gs, elves) || eq.AttachedTo != elves {
		t.Fatal("the new creature is equipped and stays")
	}
}

// Sibling (not on the benchmark): Grafted Wargear leaving the battlefield
// also unattaches it (CR 701.3d), so the creature is sacrificed.
func TestBecomesUnattached_WargearLeaves(t *testing.T) {
	gs, eq, wurm, _ := unattachGame(t, "Grafted Wargear")
	DestroyPermanent(gs, eq, nil)
	StateBasedActions(gs)
	DrainStack(gs)
	if unattachOnBattlefield(gs, wurm) {
		t.Fatal("Grafted Wargear leaving the battlefield sacrifices the creature it equipped")
	}
}
