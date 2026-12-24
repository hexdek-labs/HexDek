package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "Enchanted creature gets +1/+1 for each enchantment you control and has
// first strike" (Ethereal Armor) exports as aura_buff [1, 1] with the
// "for each" count and the keyword tail dropped: a flat +1/+1, no first
// strike (tape r3 g202 #1073). Rows are verbatim prod ast_dataset.jsonl
// entries.
const auraForEachRows = `
{"name": "All That Glitters", "oracle_text": "Enchant creature\nEnchanted creature gets +1/+1 for each artifact and/or enchantment you control.", "type_line": "Enchantment — Aura", "mana_cost": "{1}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "All That Glitters", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature", "args": [], "raw": "enchant creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "aura_buff", "args": [1, 1], "layer": null}, "raw": "enchanted creature gets +1/+1 for each artifact and/or enchantment you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ethereal Armor", "oracle_text": "Enchant creature\nEnchanted creature gets +1/+1 for each enchantment you control and has first strike.", "type_line": "Enchantment — Aura", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Ethereal Armor", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature", "args": [], "raw": "enchant creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "aura_buff", "args": [1, 1], "layer": null}, "raw": "enchanted creature gets +1/+1 for each enchantment you control and has first strike"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func auraForEachAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(auraForEachRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return ast
}

func TestAuraForEach_EtherealArmorScalesAndGrantsFirstStrike(t *testing.T) {
	gs := newFixtureGame(t)
	bear := addBattlefield(gs, 0, "Lyse Hext", 2, 2, "creature")
	armor := addBattlefieldWithAST(gs, 0, "Ethereal Armor", 0, 0, auraForEachAST(t, "Ethereal Armor"), "enchantment", "aura")
	armor.AttachedTo = bear
	addBattlefield(gs, 0, "Security Bypass", 0, 0, "enchantment", "aura")
	addBattlefield(gs, 1, "Opponent's Enchantment", 0, 0, "enchantment")
	RegisterContinuousEffectsForPermanent(gs, armor)
	gs.InvalidateCharacteristicsCache()
	if p, tg := gs.PowerOf(bear), gs.ToughnessOf(bear); p != 4 || tg != 4 {
		t.Errorf("enchanted creature is %d/%d with two enchantments you control, want 4/4", p, tg)
	}
	if !gs.HasKeywordOf(bear, "first strike") {
		t.Errorf("enchanted creature has no first strike")
	}
	// A third enchantment raises it.
	addBattlefield(gs, 0, "Third Enchantment", 0, 0, "enchantment")
	gs.InvalidateCharacteristicsCache()
	if p := gs.PowerOf(bear); p != 5 {
		t.Errorf("enchanted creature power %d with three enchantments, want 5", p)
	}
}

// "for each artifact and/or enchantment you control" counts a permanent
// that is both once.
func TestAuraForEach_AllThatGlittersAndOr(t *testing.T) {
	gs := newFixtureGame(t)
	bear := addBattlefield(gs, 0, "Bear", 2, 2, "creature")
	atg := addBattlefieldWithAST(gs, 0, "All That Glitters", 0, 0, auraForEachAST(t, "All That Glitters"), "enchantment", "aura")
	atg.AttachedTo = bear
	addBattlefield(gs, 0, "Sol Ring", 0, 0, "artifact")
	addBattlefield(gs, 0, "Enchanted Artifact", 0, 0, "artifact", "enchantment")
	RegisterContinuousEffectsForPermanent(gs, atg)
	gs.InvalidateCharacteristicsCache()
	// All That Glitters itself, Sol Ring, and the artifact enchantment: 3.
	if p := gs.PowerOf(bear); p != 5 {
		t.Errorf("enchanted creature power %d, want 5 (+3)", p)
	}
}
