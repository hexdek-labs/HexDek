package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r5 g406: "Equipped creature gets +1/-1" (Skullclamp) never applied.
// The plain equip_buff static kind (179 prod Equipment: Skullclamp,
// Bloodthorn Flail, Slayer's Plate, Deathrender, ...) was missing from the
// attachment-buff scan, so these Equipment gave no P/T at all. Verbatim prod
// AST rows.
const equipBuffRows = `
{"name": "Bloodthorn Flail", "oracle_text": "Equipped creature gets +2/+1.\nEquip—Pay {3} or discard a card.", "type_line": "Artifact — Equipment", "mana_cost": "{B}", "cmc": 1.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Bloodthorn Flail", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "equip_buff", "args": [2, 1, {"__ast_type__": "Filter", "base": "equipped_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "equipped creature gets +2/+1"}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{3} or discard a card"], "raw": "equip-pay {3} or discard a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Skullclamp", "oracle_text": "Equipped creature gets +1/-1.\nWhenever equipped creature dies, draw two cards.\nEquip {1}", "type_line": "Artifact — Equipment", "mana_cost": "{1}", "cmc": 1.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Skullclamp", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "equip_buff", "args": [1, -1, {"__ast_type__": "Filter", "base": "equipped_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "equipped creature gets +1/-1"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "equipped_trigger", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["dies, draw two cards"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever equipped creature dies, draw two cards"}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{1}"], "raw": "equip {1}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func equipBuffSetup(t *testing.T, equipName string, pow, tough int) (*GameState, *Permanent, *Permanent) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(equipBuffRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(equipName)
	if !ok {
		t.Fatalf("no row %q", equipName)
	}
	gs := NewGameState(2, rand.New(rand.NewSource(7)), nil)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	eq := addBattlefieldWithAST(gs, 0, equipName, 0, 0, ast, "artifact", "equipment")
	RegisterContinuousEffectsForPermanent(gs, eq)
	cr := addBattlefield(gs, 0, "Bearer", pow, tough, "creature", "human")
	eq.AttachedTo = cr
	gs.InvalidateCharacteristicsCache()
	return gs, eq, cr
}

func TestEquipBuff_BloodthornFlailGivesPlusTwoPlusOne(t *testing.T) {
	gs, eq, cr := equipBuffSetup(t, "Bloodthorn Flail", 2, 2)
	if gs.PowerOf(cr) != 4 || gs.ToughnessOf(cr) != 3 {
		t.Fatalf("equipped 2/2 is %d/%d, want 4/3", gs.PowerOf(cr), gs.ToughnessOf(cr))
	}
	eq.AttachedTo = nil
	gs.InvalidateCharacteristicsCache()
	if gs.PowerOf(cr) != 2 || gs.ToughnessOf(cr) != 2 {
		t.Fatalf("unequipped creature is %d/%d, want 2/2", gs.PowerOf(cr), gs.ToughnessOf(cr))
	}
}

func TestEquipBuff_SkullclampKillsAOneToughnessCreature(t *testing.T) {
	gs, _, cr := equipBuffSetup(t, "Skullclamp", 2, 1)
	if gs.PowerOf(cr) != 3 || gs.ToughnessOf(cr) != 0 {
		t.Fatalf("Skullclamped 2/1 is %d/%d, want 3/0", gs.PowerOf(cr), gs.ToughnessOf(cr))
	}
	StateBasedActions(gs)
	for _, p := range gs.Seats[0].Battlefield {
		if p == cr {
			t.Fatal("a 0-toughness Skullclamped creature survived state-based actions")
		}
	}
}
