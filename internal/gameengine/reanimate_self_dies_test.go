package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "When this creature dies, if it was a creature, return it to the
// battlefield under its owner's control. It's an enchantment. (It's not a
// creature.)" The return found nothing (Reanimate{that_thing} searched
// the graveyard with a filter no card matches) and the rider was never
// read. Rows are verbatim export entries.
const enduringRows = `
{"name": "Enduring Vitality", "oracle_text": "Vigilance\nCreatures you control have \"{T}: Add one mana of any color.\"\nWhen Enduring Vitality dies, if it was a creature, return it to the battlefield under its owner's control. It's an enchantment. (It's not a creature.)", "type_line": "Enchantment Creature — Elk Glimmer", "mana_cost": "{1}{G}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Enduring Vitality", "abilities": [{"__ast_type__": "Keyword", "name": "vigilance", "args": [], "raw": "vigilance"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["creatures you control have \"{t}: add one mana of any color.\""], "layer": null}, "raw": "creatures you control have \"{t}: add one mana of any color.\""}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "die", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "it_was_a_creature", "args": []}, "body": {"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "that_thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "exile", "destination": "battlefield", "controller": "owner", "with_modifications": []}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "when ~ dies, if it was a creature, return it to the battlefield under its owner's control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "is_enchantment_rider", "args": [], "layer": null}, "raw": "it's an enchantment"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Enduring Curiosity", "oracle_text": "Flash\nWhenever a creature you control deals combat damage to a player, draw a card.\nWhen Enduring Curiosity dies, if it was a creature, return it to the battlefield under its owner's control. It's an enchantment. (It's not a creature.)", "type_line": "Enchantment Creature — Cat Glimmer", "mana_cost": "{2}{U}{U}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Enduring Curiosity", "abilities": [{"__ast_type__": "Keyword", "name": "flash", "args": [], "raw": "flash"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "combat_damage_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature you control deals combat damage to a player, draw a card"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "die", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "it_was_a_creature", "args": []}, "body": {"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "that_thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "exile", "destination": "battlefield", "controller": "owner", "with_modifications": []}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "when ~ dies, if it was a creature, return it to the battlefield under its owner's control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "is_enchantment_rider", "args": [], "layer": null}, "raw": "it's an enchantment"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func enduringGame(t *testing.T, name string) (*GameState, *Permanent) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(enduringRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(71)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	p := addBattlefieldWithAST(gs, 0, name, 3, 3, ast, "enchantment", "creature")
	RegisterContinuousEffectsForPermanent(gs, p)
	return gs, p
}

func enduringOnBattlefield(gs *GameState, name string) *Permanent {
	for _, p := range gs.Seats[0].Battlefield {
		if p != nil && p.Card != nil && p.Card.Name == name {
			return p
		}
	}
	return nil
}

func enduringKill(t *testing.T, gs *GameState, p *Permanent) {
	t.Helper()
	DestroyPermanent(gs, p, nil)
	StateBasedActions(gs)
	DrainStack(gs)
	StateBasedActions(gs)
}

func TestEnduringReturn_VitalityComesBackAsEnchantment(t *testing.T) {
	gs, p := enduringGame(t, "Enduring Vitality")
	enduringKill(t, gs, p)
	back := enduringOnBattlefield(gs, "Enduring Vitality")
	if back == nil {
		t.Fatal("Enduring Vitality must return to the battlefield when it dies")
	}
	if gs.IsCreatureOf(back) {
		t.Fatal("the returned Enduring Vitality is not a creature")
	}
	if !gs.HasTypeOf(back, "enchantment") {
		t.Fatal("the returned Enduring Vitality is an enchantment")
	}
}

// Sibling (not on the benchmark): Enduring Curiosity returns once; destroyed
// again as a non-creature it stays in the graveyard.
func TestEnduringReturn_CuriosityOnlyOnce(t *testing.T) {
	gs, p := enduringGame(t, "Enduring Curiosity")
	enduringKill(t, gs, p)
	back := enduringOnBattlefield(gs, "Enduring Curiosity")
	if back == nil || gs.IsCreatureOf(back) {
		t.Fatalf("Enduring Curiosity must return as a non-creature, got %v", back)
	}
	enduringKill(t, gs, back)
	if enduringOnBattlefield(gs, "Enduring Curiosity") != nil {
		t.Fatal("destroyed as an enchantment it does not die, so it does not return again")
	}
	if n := len(gs.Seats[0].Graveyard); n != 1 {
		t.Fatalf("graveyard holds %d cards, want 1", n)
	}
}
