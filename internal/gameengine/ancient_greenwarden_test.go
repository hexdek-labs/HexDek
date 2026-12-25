package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r6 g504 #980-985, #1138-1143: with Ancient Greenwarden out,
// Territory Culler's landfall triggered only once per land. Rows generated
// by scripts/export_ast_dataset.py from hexdek.dev oracle text.
const greenwardenRows = `{"name": "Ancient Greenwarden", "oracle_text": "Reach (This creature can block creatures with flying.)\nYou may play lands from your graveyard.\nIf a land entering causes a triggered ability of a permanent you control to trigger, that ability triggers an additional time.", "type_line": "Creature — Elemental", "mana_cost": "{4}{G}{G}", "cmc": 6, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Ancient Greenwarden", "abilities": [{"__ast_type__": "Keyword", "name": "reach", "args": [], "raw": "reach"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "play_lands_from_zone", "args": ["graveyard"], "layer": null}, "raw": "you may play lands from your graveyard"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["a land entering causes a triggered ability of a permanent you control to trigger", "that ability triggers an additional time"], "layer": null}, "raw": "if a land entering causes a triggered ability of a permanent you control to trigger, that ability triggers an additional time"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Steppe Lynx", "oracle_text": "Landfall — Whenever a land you control enters, this creature gets +2/+2 until end of turn.", "type_line": "Creature — Cat", "mana_cost": "{W}", "cmc": 1, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Steppe Lynx", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["landfall", "triggered", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "tribe_you_control_etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Buff", "kind": "buff", "power": 2, "toughness": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a land you control enters, this creature gets +2/+2 until end of turn"}], "layer": null}, "raw": "landfall - whenever a land you control enters, this creature gets +2/+2 until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func greenwardenGame(t *testing.T) *GameState {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(greenwardenRows))
	if err != nil {
		t.Fatal(err)
	}
	gw, _ := corpus.Get("Ancient Greenwarden")
	lynx, _ := corpus.Get("Steppe Lynx")
	gs := newFixtureGame(t)
	warden := addBattlefieldWithAST(gs, 0, "Ancient Greenwarden", 5, 7, gw, "creature")
	RegisterReplacementsForPermanent(gs, warden)
	addBattlefieldWithAST(gs, 0, "Steppe Lynx", 0, 1, lynx, "creature")
	addLibrary(gs, 0, "L1", "L2", "L3", "L4")
	return gs
}

func TestAncientGreenwarden_LandfallTriggersTwice(t *testing.T) {
	gs := greenwardenGame(t)
	land := addBattlefieldWithAST(gs, 0, "Forest", 0, 0, &gameast.CardAST{Name: "Forest"}, "land")
	FirePermanentETBTriggers(gs, land)
	if got := triggerPushCount(gs); got != 2 {
		t.Fatalf("Steppe Lynx's landfall was pushed %d times, want 2 (Ancient Greenwarden)", got)
	}
}

func TestAncientGreenwarden_NonlandEntryNotDoubled(t *testing.T) {
	gs := greenwardenGame(t)
	addBattlefieldWithAST(gs, 0, "Soul Warden", 1, 1, makeObserverETBCreature("Soul Warden"), "creature")
	bear := addBattlefieldWithAST(gs, 0, "Grizzly Bears", 2, 2, &gameast.CardAST{Name: "Grizzly Bears"}, "creature")
	FirePermanentETBTriggers(gs, bear)
	if got := triggerPushCount(gs); got != 1 {
		t.Fatalf("a creature entering pushed %d triggers, want 1 (Greenwarden only doubles land-caused triggers)", got)
	}
}
