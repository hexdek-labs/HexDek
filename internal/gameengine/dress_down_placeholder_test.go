package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Dress Down's "Creatures lose all abilities." exported as a
// "<per-card:...>" placeholder, so the layer-6 effect never registered and
// creatures kept their abilities (Grave Titan still made Zombies). The
// placeholder static now reads its printed line. Rows are verbatim; four
// seats.
const dressDownRows = `{"name": "Dress Down", "oracle_text": "Flash\nWhen this enchantment enters, draw a card.\nCreatures lose all abilities.\nAt the beginning of the end step, sacrifice this enchantment.", "type_line": "Enchantment", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Dress Down", "abilities": [{"__ast_type__": "Keyword", "name": "flash", "args": [], "raw": "Flash"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["<per-card:dress_down_etb_draw>"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "<per-card:dress_down_etb_draw>"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["dress_down_creatures_lose_all_abilities"], "layer": null}, "raw": "<per-card:dress_down_creatures_lose_all_abilities>"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "end_step", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["<per-card:dress_down_endstep_sac>"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "<per-card:dress_down_endstep_sac>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Humility", "oracle_text": "All creatures lose all abilities and have base power and toughness 1/1.", "type_line": "Enchantment", "mana_cost": "{2}{W}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Humility", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["all creatures lose all abilities and have base power and toughness 1/1"], "layer": null}, "raw": "all creatures lose all abilities and have base power and toughness 1/1"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func dressDownGame(t *testing.T, name string, types ...string) (*GameState, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(dressDownRows))
	if err != nil {
		t.Fatal(err)
	}
	a, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(613)), nil)
	p := addBattlefieldWithAST(gs, 0, name, 0, 0, a, types...)
	RegisterContinuousEffectsForPermanent(gs, p)
	return gs, p
}

func TestDressDown_CreaturesLoseAllAbilities(t *testing.T) {
	gs, dd := dressDownGame(t, "Dress Down", "enchantment")
	mine := addBattlefield(gs, 0, "Serra Angel", 4, 4, "creature", "angel")
	theirs := addBattlefield(gs, 2, "Grave Titan", 6, 6, "creature", "giant")
	gs.InvalidateCharacteristicsCache()
	if !gs.HasLostAllAbilities(mine) || !gs.HasLostAllAbilities(theirs) {
		t.Fatalf("every creature loses all abilities: mine=%v theirs=%v", gs.HasLostAllAbilities(mine), gs.HasLostAllAbilities(theirs))
	}
	if gs.HasLostAllAbilities(dd) {
		t.Fatal("Dress Down itself is not a creature")
	}
}

// Control (not on the benchmark): Humility, whose line is parsed text,
// still works through the same reader.
func TestDressDown_HumilityControl(t *testing.T) {
	gs, _ := dressDownGame(t, "Humility", "enchantment")
	bear := addBattlefield(gs, 1, "Grizzly Bears", 2, 2, "creature", "bear")
	gs.InvalidateCharacteristicsCache()
	if !gs.HasLostAllAbilities(bear) {
		t.Fatal("Humility: creatures lose all abilities")
	}
}
