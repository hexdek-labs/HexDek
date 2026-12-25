package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r6 g502: Lyse Hext carried Aether Tunnel ("gets +1/+0 and can't be
// blocked") and Brotherhood Regalia ("has ward {2}, is an Assassin ..., and
// can't be blocked") and was blocked by a Soldier token. Verbatim prod AST
// rows.
const attachedUnblockableRows = `
{"name": "Aether Tunnel", "oracle_text": "Enchant creature\nEnchanted creature gets +1/+0 and can't be blocked.", "type_line": "Enchantment — Aura", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Aether Tunnel", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature", "args": [], "raw": "enchant creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "aura_buff", "args": [1, 0], "layer": null}, "raw": "enchanted creature gets +1/+0 and can't be blocked"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Brotherhood Regalia", "oracle_text": "Equipped creature has ward {2}, is an Assassin in addition to its other types, and can't be blocked.\nEquip legendary creature {1}\nEquip {3} ({3}: Attach to target creature you control. Equip only as a sorcery.)", "type_line": "Artifact — Equipment", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Brotherhood Regalia", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "equip_grant", "args": ["ward {2}, is an assassin in addition to its other types, and can't be blocked", {"__ast_type__": "Filter", "base": "equipped_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "equipped creature has ward {2}, is an assassin in addition to its other types, and can't be blocked"}, {"__ast_type__": "Keyword", "name": "equip legendary creature", "args": ["{1}"], "raw": "equip legendary creature {1}"}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{3}"], "raw": "equip {3}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestAttachedUnblockableTail(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(attachedUnblockableRows)))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, sub string }{{"Aether Tunnel", "aura"}, {"Brotherhood Regalia", "equipment"}} {
		ast, ok := c.Get(tc.name)
		if !ok {
			t.Fatalf("no row %q", tc.name)
		}
		gs := NewGameState(2, rand.New(rand.NewSource(37)), nil)
		gs.Turn, gs.Active = 4, 0
		gs.Phase, gs.Step = "combat", "declare_blockers"
		lyse := addBattlefield(gs, 0, "Lyse Hext", 2, 2, "creature", "human")
		a := addBattlefieldWithAST(gs, 0, tc.name, 0, 0, ast, "artifact", tc.sub)
		a.AttachedTo = lyse
		RegisterContinuousEffectsForPermanent(gs, a)
		gs.InvalidateCharacteristicsCache()
		blocker := addBattlefield(gs, 1, "Soldier", 1, 1, "creature", "soldier")
		if CanBlockGS(gs, lyse, blocker) {
			t.Errorf("%s: the attached creature can be blocked", tc.name)
		}
		a.AttachedTo = nil
		gs.InvalidateCharacteristicsCache()
		if !CanBlockGS(gs, lyse, blocker) {
			t.Errorf("%s: the creature is still unblockable after the attachment moved", tc.name)
		}
	}
}

// Tape r6 g502: Steel of the Godhead on white-and-blue Lyse Hext gave
// neither +1/+1 and lifelink nor +1/+1 and can't be blocked.
const steelGodheadRow = `{"name": "Steel of the Godhead", "oracle_text": "Enchant creature\nAs long as enchanted creature is white, it gets +1/+1 and has lifelink. (Damage dealt by the creature also causes its controller to gain that much life.)\nAs long as enchanted creature is blue, it gets +1/+1 and can't be blocked.", "type_line": "Enchantment — Aura", "mana_cost": "{2}{W/U}", "cmc": 3.0, "colors": ["U", "W"], "ast": {"__ast_type__": "CardAST", "name": "Steel of the Godhead", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature", "args": [], "raw": "enchant creature"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as enchanted creature is white, it gets +1/+1 and has lifelink"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as enchanted creature is white, it gets +1/+1 and has lifelink"], "layer": null}, "raw": "as long as enchanted creature is white, it gets +1/+1 and has lifelink"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as enchanted creature is blue, it gets +1/+1 and can't be blocked"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as enchanted creature is blue, it gets +1/+1 and can't be blocked"], "layer": null}, "raw": "as long as enchanted creature is blue, it gets +1/+1 and can't be blocked"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestSteelOfTheGodhead_ColorGatedBonuses(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(steelGodheadRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Steel of the Godhead")
	gs := NewGameState(2, rand.New(rand.NewSource(39)), nil)
	gs.Turn, gs.Active = 4, 0
	lyse := addBattlefield(gs, 0, "Lyse Hext", 2, 2, "creature", "human")
	lyse.Card.Colors = []string{"W", "U"}
	green := addBattlefield(gs, 0, "Bear", 2, 2, "creature", "bear")
	green.Card.Colors = []string{"G"}
	steel := addBattlefieldWithAST(gs, 0, "Steel of the Godhead", 0, 0, ast, "enchantment", "aura")
	steel.AttachedTo = lyse
	RegisterContinuousEffectsForPermanent(gs, steel)
	gs.InvalidateCharacteristicsCache()
	if gs.PowerOf(lyse) != 4 || gs.ToughnessOf(lyse) != 4 {
		t.Fatalf("white-and-blue Lyse is %d/%d, want 4/4", gs.PowerOf(lyse), gs.ToughnessOf(lyse))
	}
	if !gs.HasKeywordOf(lyse, "lifelink") {
		t.Fatal("white Lyse didn't get lifelink")
	}
	blocker := addBattlefield(gs, 1, "Soldier", 1, 1, "creature", "soldier")
	if CanBlockGS(gs, lyse, blocker) {
		t.Fatal("blue Lyse can be blocked")
	}
	steel.AttachedTo = green
	gs.InvalidateCharacteristicsCache()
	if gs.PowerOf(green) != 2 || gs.HasKeywordOf(green, "lifelink") {
		t.Fatal("a green creature got Steel of the Godhead's bonuses")
	}
}
