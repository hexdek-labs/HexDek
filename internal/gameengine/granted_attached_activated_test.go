package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "Enchanted creature has '{T}: This creature deals 1 damage to any
// target.'" (granted_group_activated.go, attached grants): the quoted
// ability was text the engine never gave the creature. Candidate re-export
// rows (the parsed ability rides as the third arg), 4 seats.
func attachedGrantSetup(t *testing.T, name string, types ...string) (*GameState, *Permanent, *Permanent) {
	t.Helper()
	gs, _ := groupGrantGame(t)
	c, err := astload.LoadReader(strings.NewReader(attachedGrantRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	bear := addBattlefieldWithAST(gs, 0, "Bear", 2, 2, &gameast.CardAST{Name: "Bear"}, "creature")
	att := addBattlefieldWithAST(gs, 0, name, 0, 0, ast, types...)
	att.AttachedTo = bear
	return gs, bear, att
}

func TestAttachedGrant_PsionicGift(t *testing.T) {
	gs, bear, gift := attachedGrantSetup(t, "Psionic Gift", "enchantment", "aura")
	other := addBattlefieldWithAST(gs, 0, "Elk", 2, 2, &gameast.CardAST{Name: "Elk"}, "creature")
	RefreshBorrowedActivated(gs, 0)
	if groupGrantActivated(other) >= 0 || groupGrantActivated(gift) >= 0 {
		t.Fatalf("the ability went to something other than the enchanted creature")
	}
	idx := groupGrantActivated(bear)
	if idx < 0 {
		t.Fatalf("the enchanted Bear has no {T} ability")
	}
	if err := ActivateAbility(gs, 0, bear, idx, []Target{{Kind: TargetKindSeat, Seat: 2}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	DrainStack(gs)
	lost := 0
	for i := 1; i < 4; i++ {
		lost += 40 - gs.Seats[i].Life
	}
	if !bear.Tapped || lost != 1 {
		t.Errorf("Bear tapped=%v, opponents lost %d, want tapped and 1", bear.Tapped, lost)
	}
	// Moved off the Bear, the ability goes with the Aura.
	gift.AttachedTo = other
	RefreshBorrowedActivated(gs, 0)
	if groupGrantActivated(bear) >= 0 || groupGrantActivated(other) < 0 {
		t.Errorf("the ability did not follow the Aura to the Elk")
	}
}

func TestAttachedGrant_HeavyArbalest(t *testing.T) {
	gs, bear, _ := attachedGrantSetup(t, "Heavy Arbalest", "artifact", "equipment")
	RefreshBorrowedActivated(gs, 0)
	idx := groupGrantActivated(bear)
	if idx < 0 {
		t.Fatalf("the equipped Bear has no {T} ability")
	}
	if err := ActivateAbility(gs, 0, bear, idx, []Target{{Kind: TargetKindSeat, Seat: 3}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	DrainStack(gs)
	lost := 0
	for i := 1; i < 4; i++ {
		lost += 40 - gs.Seats[i].Life
	}
	if lost != 2 {
		t.Errorf("opponents lost %d, want 2", lost)
	}
}

// Blazing Torch's "{T}, Sacrifice ~: ~ deals 2 damage" names the Torch:
// it is not copied onto the creature (the creature would be sacrificed).
func TestAttachedGrant_TildeStaysOff(t *testing.T) {
	gs, bear, _ := attachedGrantSetup(t, "Blazing Torch", "artifact", "equipment")
	RefreshBorrowedActivated(gs, 0)
	if groupGrantActivated(bear) >= 0 {
		t.Errorf("Blazing Torch's self-referencing ability was copied onto the creature")
	}
}

const attachedGrantRows = `{"name": "Heavy Arbalest", "oracle_text": "Equipped creature doesn't untap during its controller's untap step.\nEquipped creature has \"{T}: This creature deals 2 damage to any target.\"\nEquip {4}", "type_line": "Artifact — Equipment", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Heavy Arbalest", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "equip_no_untap", "args": [{"__ast_type__": "Filter", "base": "equipped_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "equipped creature doesn't untap during its controller's untap step"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "equip_inline_ability", "args": ["{t}: this creature deals 2 damage to any target.", {"__ast_type__": "Filter", "base": "equipped_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 2, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "{t}: this creature deals 2 damage to any target"}], "layer": null}, "raw": "equipped creature has \"{t}: this creature deals 2 damage to any target.\""}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{4}"], "raw": "equip {4}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Psionic Gift", "oracle_text": "Enchant creature\nEnchanted creature has \"{T}: This creature deals 1 damage to any target.\"", "type_line": "Enchantment — Aura", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Psionic Gift", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature", "args": [], "raw": "enchant creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "aura_inline_ability", "args": ["{t}: this creature deals 1 damage to any target.", {"__ast_type__": "Filter", "base": "enchanted_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "{t}: this creature deals 1 damage to any target"}], "layer": null}, "raw": "enchanted creature has \"{t}: this creature deals 1 damage to any target.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Blazing Torch", "oracle_text": "Equipped creature can't be blocked by Vampires or Zombies.\nEquipped creature has \"{T}, Sacrifice Blazing Torch: Blazing Torch deals 2 damage to any target.\"\nEquip {1} ({1}: Attach to target creature you control. Equip only as a sorcery.)", "type_line": "Artifact — Equipment", "mana_cost": "{1}", "cmc": 1.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Blazing Torch", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "equip_restriction", "args": ["be blocked by vampires or zombies", {"__ast_type__": "Filter", "base": "equipped_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "equipped creature can't be blocked by vampires or zombies"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "equip_inline_ability", "args": ["{t}, sacrifice ~: ~ deals 2 damage to any target.", {"__ast_type__": "Filter", "base": "equipped_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 2, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "{t}, sacrifice ~: ~ deals 2 damage to any target"}], "layer": null}, "raw": "equipped creature has \"{t}, sacrifice ~: ~ deals 2 damage to any target.\""}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{1}"], "raw": "equip {1}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
