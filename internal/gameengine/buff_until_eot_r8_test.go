package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r8 g704 (#1418-#1421, #1443-#1446): Glacier Godmaw's landfall
// "creatures you control get +1/+1 and gain vigilance and haste until end
// of turn" logged the +1/+1 with duration=permanent. The exporter gives a
// pump that shares its sentence with a keyword grant duration "permanent"
// (44 corpus abilities: Garruk Wildspeaker's -4, Jubilation, ...), so each
// handed out a permanent anthem. Rows are the verbatim prod
// ast_dataset.jsonl entries.
const buffEOTRows = `
{"name": "Jubilation", "oracle_text": "When this creature enters, creatures you control get +2/+2 and gain trample until end of turn.\nEncore {7}{G}{G} ({7}{G}{G}, Exile this card from your graveyard: For each opponent, create a token copy that attacks that opponent this turn if able. They gain haste. Sacrifice them at the beginning of the next end step. Activate only as a sorcery.)", "type_line": "Creature — Elemental Incarnation", "mana_cost": "{5}{G}", "cmc": 6.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Jubilation", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Buff", "kind": "buff", "power": 2, "toughness": 2, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "permanent"}, {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "trample", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}]}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, creatures you control get +2/+2 and gain trample until end of turn"}, {"__ast_type__": "Keyword", "name": "encore", "args": ["{7}{g}{g}"], "raw": "encore {7}{g}{g}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Glacier Godmaw", "oracle_text": "Trample\nWhen this creature enters, create a Lander token. (It's an artifact with \"{2}, {T}, Sacrifice this token: Search your library for a basic land card, put it onto the battlefield tapped, then shuffle.\")\nLandfall — Whenever a land you control enters, creatures you control get +1/+1 and gain vigilance and haste until end of turn.", "type_line": "Creature — Leviathan", "mana_cost": "{5}{G}{G}", "cmc": 7.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Glacier Godmaw", "abilities": [{"__ast_type__": "Keyword", "name": "trample", "args": [], "raw": "trample"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": ["lander"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, create a lander token"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["landfall", "triggered", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "tribe_you_control_etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Buff", "kind": "buff", "power": 1, "toughness": 1, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "permanent"}, {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "vigilance", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "each", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "haste", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a land you control enters, creatures you control get +1/+1 and gain vigilance and haste until end of turn"}], "layer": null}, "raw": "landfall - whenever a land you control enters, creatures you control get +1/+1 and gain vigilance and haste until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func buffEOTAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(buffEOTRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	return ast
}

func TestBuffEOT_GlacierGodmawLandfallPumpEndsAtEndOfTurn(t *testing.T) {
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	gm := addBattlefield(gs, 0, "Glacier Godmaw", 6, 6, "creature")
	gm.Card.AST = buffEOTAST(t, "Glacier Godmaw")
	bear := addBattlefield(gs, 0, "Bear", 2, 2, "creature")
	land := addBattlefield(gs, 0, "Forest", 0, 0, "land")
	FireObserverETBTriggers(gs, land)
	DrainStack(gs)
	if got := gs.PowerOf(bear); got != 3 {
		t.Fatalf("Bear power %d after landfall, want 3", got)
	}
	ScanExpiredDurations(gs, "ending", "cleanup")
	if got := gs.PowerOf(bear); got != 2 {
		t.Fatalf("Bear power %d after cleanup, want 2: the landfall +1/+1 is until end of turn", got)
	}
}

func TestBuffEOT_JubilationETBPumpEndsAtEndOfTurn(t *testing.T) {
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	bear := addBattlefield(gs, 0, "Bear", 2, 2, "creature")
	j := addBattlefield(gs, 0, "Jubilation", 2, 2, "creature")
	j.Card.AST = buffEOTAST(t, "Jubilation")
	FirePermanentETBTriggers(gs, j)
	DrainStack(gs)
	if got := gs.PowerOf(bear); got != 4 {
		t.Fatalf("Bear power %d after Jubilation entered, want 4", got)
	}
	ScanExpiredDurations(gs, "ending", "cleanup")
	if got := gs.PowerOf(bear); got != 2 {
		t.Fatalf("Bear power %d after cleanup, want 2", got)
	}
}
