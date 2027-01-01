package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Whenever a creature dealt damage by this creature this turn dies" —
// the engine records which source damaged which permanent this turn
// (damaged_by.go) and the death observer reads it (graveyard_actor.go).
// Before, nothing recorded the damage source and these ~25 triggers never
// fired. 4 seats; verbatim rows.

func damagedByAST(t *testing.T, name string) *Card {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(damagedByRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	return &Card{Name: name, AST: ast}
}

func damagedByGame(t *testing.T) *GameState {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 3, 0, "combat", "combat_damage"
	return gs
}

// Sengir Vampire kills a blocker in combat: +1/+1 counter. A creature it
// did not damage dying does nothing.
func TestDamagedBy_SengirVampire(t *testing.T) {
	gs := damagedByGame(t)
	sv := addBattlefield(gs, 0, "Sengir Vampire", 4, 4, "creature")
	sv.Card.AST = damagedByAST(t, "Sengir Vampire").AST
	other := addBattlefield(gs, 2, "Other", 2, 2, "creature")
	DestroyPermanent(gs, other, nil)
	DrainStack(gs)
	if sv.Counters["+1/+1"] != 0 {
		t.Fatalf("an undamaged creature's death counted")
	}
	victim := addBattlefield(gs, 2, "Victim", 2, 2, "creature")
	applyCombatDamageToCreature(gs, sv, 4, victim)
	StateBasedActions(gs)
	DrainStack(gs)
	if sv.Counters["+1/+1"] != 1 {
		t.Errorf("+1/+1 counters %d, want 1", sv.Counters["+1/+1"])
	}
}

// Abattoir Ghoul (not on the benchmark): "you gain life equal to that
// creature's toughness"; the damage record wears off at cleanup.
func TestDamagedBy_AbattoirGhoulAndCleanup(t *testing.T) {
	gs := damagedByGame(t)
	g := addBattlefield(gs, 0, "Abattoir Ghoul", 3, 2, "creature")
	g.Card.AST = damagedByAST(t, "Abattoir Ghoul").AST
	victim := addBattlefield(gs, 2, "Victim", 2, 3, "creature")
	applyCombatDamageToCreature(gs, g, 1, victim)
	if !victim.DamagedBy[g] {
		t.Fatal("damage source not recorded")
	}
	gs.Phase, gs.Step = "ending", "cleanup"
	ScanExpiredDurations(gs, "ending", "cleanup")
	if len(victim.DamagedBy) != 0 {
		t.Fatalf("damage record survived cleanup")
	}
	gs.Phase, gs.Step = "combat", "combat_damage"
	life := gs.Seats[0].Life
	applyCombatDamageToCreature(gs, g, 3, victim)
	StateBasedActions(gs)
	DrainStack(gs)
	if gs.Seats[0].Life != life+3 {
		t.Errorf("life %d, want %d", gs.Seats[0].Life, life+3)
	}
}

// Scythe of the Wretched (not on the benchmark): "by equipped creature".
func TestDamagedBy_ScytheEquippedCreature(t *testing.T) {
	gs := damagedByGame(t)
	bearer := addBattlefield(gs, 0, "Bearer", 4, 4, "creature")
	scythe := addBattlefield(gs, 0, "Scythe of the Wretched", 0, 0, "artifact", "equipment")
	scythe.Card.AST = damagedByAST(t, "Scythe of the Wretched").AST
	scythe.AttachedTo = bearer
	victim := addBattlefield(gs, 2, "Victim", 2, 2, "creature")
	applyCombatDamageToCreature(gs, bearer, 4, victim)
	StateBasedActions(gs)
	DrainStack(gs)
	mine := false
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == victim.Card {
			mine = true
		}
	}
	if !mine {
		t.Errorf("the victim did not return under the Scythe controller's control")
	}
}

// Zurgo Helmsmasher: "dealt damage by zurgo" (its name's first word).
func TestDamagedBy_ZurgoByName(t *testing.T) {
	gs := damagedByGame(t)
	z := addBattlefield(gs, 0, "Zurgo Helmsmasher", 7, 2, "creature")
	z.Card.AST = damagedByAST(t, "Zurgo Helmsmasher").AST
	victim := addBattlefield(gs, 2, "Victim", 2, 2, "creature")
	applyCombatDamageToCreature(gs, z, 7, victim)
	StateBasedActions(gs)
	DrainStack(gs)
	if z.Counters["+1/+1"] != 1 {
		t.Errorf("+1/+1 counters %d, want 1", z.Counters["+1/+1"])
	}
}

const damagedByRows = `
{"name": "Abattoir Ghoul", "oracle_text": "First strike\nWhenever a creature dealt damage by this creature this turn dies, you gain life equal to that creature's toughness.", "type_line": "Creature — Zombie", "mana_cost": "{3}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Abattoir Ghoul", "abilities": [{"__ast_type__": "Keyword", "name": "first strike", "args": [], "raw": "first strike"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "creature_dies", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "GainLife", "kind": "gain_life", "amount": "var", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature dealt damage by this creature this turn dies, you gain life equal to that creature's toughness"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Zurgo Helmsmasher", "oracle_text": "Haste\nZurgo attacks each combat if able.\nDuring your turn, Zurgo has indestructible.\nWhenever a creature dealt damage by Zurgo this turn dies, put a +1/+1 counter on Zurgo.", "type_line": "Legendary Creature — Orc Warrior", "mana_cost": "{2}{R}{W}{B}", "cmc": 5.0, "colors": ["B", "R", "W"], "ast": {"__ast_type__": "CardAST", "name": "Zurgo Helmsmasher", "abilities": [{"__ast_type__": "Keyword", "name": "haste", "args": [], "raw": "haste"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "forced_attack", "args": ["zurgo"], "layer": null}, "raw": "zurgo attacks each combat if able"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "phase_scoped_static", "args": ["during your turn, zurgo has indestructible"], "layer": null}, "raw": "during your turn, zurgo has indestructible"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "creature_dies", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "zurgo", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature dealt damage by zurgo this turn dies, put a +1/+1 counter on zurgo"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Sengir Vampire", "oracle_text": "Flying (This creature can't be blocked except by creatures with flying or reach.)\nWhenever a creature dealt damage by this creature this turn dies, put a +1/+1 counter on this creature.", "type_line": "Creature — Vampire", "mana_cost": "{3}{B}{B}", "cmc": 5.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Sengir Vampire", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "creature_dies", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature dealt damage by this creature this turn dies, put a +1/+1 counter on this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Scythe of the Wretched", "oracle_text": "Equipped creature gets +2/+2.\nWhenever a creature dealt damage by equipped creature this turn dies, return that card to the battlefield under your control. Attach this Equipment to that creature.\nEquip {4}", "type_line": "Artifact — Equipment", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Scythe of the Wretched", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "equip_buff", "args": [2, 2, {"__ast_type__": "Filter", "base": "equipped_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "equipped creature gets +2/+2"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "creature_dies", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "that_card", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "any_graveyard", "destination": "battlefield", "controller": "you", "with_modifications": []}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature dealt damage by equipped creature this turn dies, return that card to the battlefield under your control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "attach_to_target", "args": [], "layer": null}], "layer": null}, "raw": "attach this equipment to that creature"}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{4}"], "raw": "equip {4}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Vampiric Embrace", "oracle_text": "Enchant creature\nEnchanted creature gets +2/+2 and has flying.\nWhenever a creature dealt damage by enchanted creature this turn dies, put a +1/+1 counter on that creature.", "type_line": "Enchantment — Aura", "mana_cost": "{2}{B}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Vampiric Embrace", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature", "args": [], "raw": "enchant creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "aura_buff_grant", "args": [2, 2, "flying", {"__ast_type__": "Filter", "base": "enchanted_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "enchanted creature gets +2/+2 and has flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "creature_dies", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "that", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature dealt damage by enchanted creature this turn dies, put a +1/+1 counter on that creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Trophy Hunter", "oracle_text": "{1}{G}: This creature deals 1 damage to target creature with flying.\nWhenever a creature with flying dealt damage by this creature this turn dies, put a +1/+1 counter on this creature.", "type_line": "Creature — Human Archer", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Trophy Hunter", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "{1}{g}: this creature deals 1 damage to target creature with flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "creature_dies", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature with flying dealt damage by this creature this turn dies, put a +1/+1 counter on this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
