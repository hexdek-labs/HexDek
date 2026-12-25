package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// #1399: Liquimetal Torque's "{T}: Target nonland permanent becomes an
// artifact ..." and Transmutation Font's "{T}: Create your choice of a
// Blood token, a Clue token, or a Food token" did nothing. Rows are
// verbatim prod ast_dataset.jsonl entries (2026-10-16 export).
const torqueFontRows = `
{"name": "Transmutation Font", "oracle_text": "{T}: Create your choice of a Blood token, a Clue token, or a Food token.\n{3}, {T}, Sacrifice three artifact tokens with different names: Search your library for an artifact card, put it onto the battlefield, then shuffle. Activate only as a sorcery.", "type_line": "Artifact", "mana_cost": "{5}", "cmc": 5.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Transmutation Font", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["create your choice of a blood token, a clue token, or a food token"], "layer": null}, "timing_restriction": null, "raw": "{t}: create your choice of a blood token, a clue token, or a food token"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{3}", "generic": 3, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": 3, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "artifact_card", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "battlefield", "count": 1, "optional": false, "shuffle_after": true, "reveal": false, "rest": null}, "timing_restriction": "sorcery", "raw": "{3}, {t}, sacrifice three artifact tokens with different names: search your library for an artifact card, put it onto the battlefield, then shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Liquimetal Torque", "oracle_text": "{T}: Add {C}.\n{T}: Target nonland permanent becomes an artifact in addition to its other types until end of turn.", "type_line": "Artifact", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Liquimetal Torque", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "animate_subject", "args": [["subj", "target nonland permanent"], ["pt", ""], ["descr", "an"], ["type", "artifact"]], "layer": null}, "timing_restriction": null, "raw": "{t}: target nonland permanent becomes an artifact in addition to its other types until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func torqueFontAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(torqueFontRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return ast
}

func TestLiquimetalTorque_TargetBecomesArtifactUntilEOT(t *testing.T) {
	gs := newFixtureGame(t)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	tq := addBattlefieldWithAST(gs, 0, "Liquimetal Torque", 0, 0, torqueFontAST(t, "Liquimetal Torque"), "artifact")
	bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature", "bear")
	if err := ActivateAbility(gs, 0, tq, 1, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if !bear.IsArtifact() {
		t.Fatal("the target did not become an artifact")
	}
	ScanExpiredDurations(gs, "ending", "cleanup")
	if bear.IsArtifact() {
		t.Fatal("still an artifact after cleanup (until end of turn)")
	}
}

func TestTransmutationFont_CreatesAChosenToken(t *testing.T) {
	gs := newFixtureGame(t)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	f := addBattlefieldWithAST(gs, 0, "Transmutation Font", 0, 0, torqueFontAST(t, "Transmutation Font"), "artifact")
	before := len(gs.Seats[0].Battlefield)
	if err := ActivateAbility(gs, 0, f, 0, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if got := len(gs.Seats[0].Battlefield) - before; got != 1 {
		t.Fatalf("%d tokens created, want 1", got)
	}
}
