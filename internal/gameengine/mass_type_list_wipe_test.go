package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Lane 17 / tape r9 g804 follow-up: Nevinyrral's "destroy all artifacts,
// creatures, and enchantments" exported a Destroy filtered to artifacts
// only, so creatures and enchantments survived the wipe. Same export for
// Nevinyrral's Disk, Akroma's Vengeance, Purify ("artifacts and
// enchantments") and ~25 more. Rows are verbatim prod ast_dataset.jsonl.
const massTypeListDiskRow = `{"name": "Nevinyrral's Disk", "oracle_text": "This artifact enters tapped.\n{1}, {T}: Destroy all artifacts, creatures, and enchantments.", "type_line": "Artifact", "mana_cost": "{4}", "cmc": 4.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Nevinyrral's Disk", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_enters_tapped", "args": [], "layer": null}, "raw": "this artifact enters tapped"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{1}, {t}: destroy all artifacts, creatures, and enchantments"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

const massTypeListPurifyRow = `{"name": "Purify", "oracle_text": "Destroy all artifacts and enchantments.", "type_line": "Sorcery", "mana_cost": "{3}{W}{W}", "cmc": 5.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Purify", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy all artifacts and enchantments"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func massTypeListDestroy(t *testing.T, row, name string) gameast.Effect {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(row))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no %s row", name)
	}
	for _, ab := range ast.Abilities {
		switch a := ab.(type) {
		case *gameast.Activated:
			return a.Effect
		case *gameast.Static:
			if a.Modification != nil && a.Modification.ModKind == "typed_spell_effect" {
				return a.Modification.Args[0].(gameast.Effect)
			}
		}
	}
	t.Fatalf("%s: no destroy effect", name)
	return nil
}

func massTypeListOnBattlefield(gs *GameState, p *Permanent) bool {
	for _, q := range gs.Seats[p.Controller].Battlefield {
		if q == p {
			return true
		}
	}
	return false
}

func TestMassTypeList_NevinyrralsDiskDestroysAllThreeTypes(t *testing.T) {
	eff := massTypeListDestroy(t, massTypeListDiskRow, "Nevinyrral's Disk")
	gs := newTestGame(t, 4)
	disk := addBattlefield(gs, 0, "Nevinyrral's Disk", 0, 0, "artifact")
	bear := addBattlefield(gs, 2, "Grizzly Bears", 2, 2, "creature")
	ench := addBattlefield(gs, 3, "Propaganda", 0, 0, "enchantment")
	signet := addBattlefield(gs, 1, "Arcane Signet", 0, 0, "artifact")
	land := addBattlefield(gs, 1, "Forest", 0, 0, "land")
	ResolveEffect(gs, disk, eff)
	for _, p := range []*Permanent{disk, bear, ench, signet} {
		if massTypeListOnBattlefield(gs, p) {
			t.Errorf("%s survived Nevinyrral's Disk", p.Card.Name)
		}
	}
	if !massTypeListOnBattlefield(gs, land) {
		t.Errorf("Nevinyrral's Disk destroyed a land")
	}
}

func TestMassTypeList_PurifyDestroysArtifactsAndEnchantments(t *testing.T) {
	eff := massTypeListDestroy(t, massTypeListPurifyRow, "Purify")
	gs := newTestGame(t, 4)
	src := addBattlefield(gs, 0, "Purify", 0, 0, "sorcery")
	bear := addBattlefield(gs, 2, "Grizzly Bears", 2, 2, "creature")
	ench := addBattlefield(gs, 3, "Propaganda", 0, 0, "enchantment")
	signet := addBattlefield(gs, 1, "Arcane Signet", 0, 0, "artifact")
	ResolveEffect(gs, src, eff)
	if massTypeListOnBattlefield(gs, ench) || massTypeListOnBattlefield(gs, signet) {
		t.Fatal("Purify left an artifact or enchantment")
	}
	if !massTypeListOnBattlefield(gs, bear) {
		t.Fatal("Purify destroyed a creature")
	}
}
