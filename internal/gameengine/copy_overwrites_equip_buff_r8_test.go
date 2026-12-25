package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r8 g706 #337-#344: Saheeli, Sublime Artificer's -2 made Skullclamp a
// copy of Swiftfoot Boots until end of turn, yet the equipped Reckless
// Fireweaver still got Skullclamp's +1/-1 (2 combat damage vs 1 before).
// The equip buff was registered from Skullclamp's printed text at ETB and
// kept applying through the copy. Rows are the verbatim prod
// ast_dataset.jsonl entries.
const copyClampRows = `
{"name": "Skullclamp", "oracle_text": "Equipped creature gets +1/-1.\nWhenever equipped creature dies, draw two cards.\nEquip {1}", "type_line": "Artifact — Equipment", "mana_cost": "{1}", "cmc": 1.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Skullclamp", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "equip_buff", "args": [1, -1, {"__ast_type__": "Filter", "base": "equipped_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "equipped creature gets +1/-1"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "equipped_trigger", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["dies, draw two cards"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever equipped creature dies, draw two cards"}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{1}"], "raw": "equip {1}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Swiftfoot Boots", "oracle_text": "Equipped creature has hexproof and haste. (It can't be the target of spells or abilities your opponents control. It can attack and {T} no matter when it came under your control.)\nEquip {1} ({1}: Attach to target creature you control. Equip only as a sorcery.)", "type_line": "Artifact — Equipment", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Swiftfoot Boots", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "equip_grant", "args": ["hexproof and haste", {"__ast_type__": "Filter", "base": "equipped_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "equipped creature has hexproof and haste"}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{1}"], "raw": "equip {1}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestCopyEffect_OverwritesAnEquipmentsOwnBuff(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(copyClampRows)))
	if err != nil {
		t.Fatal(err)
	}
	clampAST, _ := corpus.Get("Skullclamp")
	bootsAST, _ := corpus.Get("Swiftfoot Boots")
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	bear := addBattlefield(gs, 0, "Bear", 2, 2, "creature")
	clamp := addBattlefield(gs, 0, "Skullclamp", 0, 0, "artifact", "equipment")
	clamp.Card.AST = clampAST
	boots := addBattlefield(gs, 0, "Swiftfoot Boots", 0, 0, "artifact", "equipment")
	boots.Card.AST = bootsAST
	RegisterContinuousEffectsForPermanent(gs, clamp)
	clamp.AttachedTo = bear
	gs.InvalidateCharacteristicsCache()
	if got := gs.PowerOf(bear); got != 3 {
		t.Fatalf("setup: equipped Bear power %d, want 3 (Skullclamp +1/-1)", got)
	}
	CopyPermanentLayeredWithTypes(gs, clamp, boots, DurationEndOfTurn, "artifact")
	if got := gs.PowerOf(bear); got != 2 {
		t.Fatalf("Bear power %d while Skullclamp is a copy of Swiftfoot Boots, want 2", got)
	}
	ScanExpiredDurations(gs, "ending", "cleanup")
	if got := gs.PowerOf(bear); got != 3 {
		t.Fatalf("Bear power %d after the copy ended, want 3", got)
	}
}
