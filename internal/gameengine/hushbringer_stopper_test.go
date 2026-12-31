package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Hushbringer: "Creatures entering or dying don't cause abilities to
// trigger." The export leaves it as a per-card placeholder static that
// nothing read: Solemn Simulacrum still drew when sacrificed. Rows are
// verbatim export entries.
const hushRows = `{"name": "Solemn Simulacrum", "oracle_text": "When this creature enters, you may search your library for a basic land card, put that card onto the battlefield tapped, then shuffle.\nWhen this creature dies, you may draw a card.", "type_line": "Artifact Creature — Golem", "mana_cost": "{4}", "cmc": 4.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Solemn Simulacrum", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "basic_land_card", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "battlefield_tapped", "count": 1, "optional": false, "shuffle_after": true, "reveal": false, "rest": null}}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, you may search your library for a basic land card, put that card onto the battlefield tapped, then shuffle"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "die", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature dies, you may draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Hushbringer", "oracle_text": "Flying, lifelink\nCreatures entering or dying don't cause abilities to trigger.", "type_line": "Creature — Faerie", "mana_cost": "{1}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Hushbringer", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "Flying"}, {"__ast_type__": "Keyword", "name": "lifelink", "args": [], "raw": "Lifelink"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["hushbringer_creature_etb_die_no_trigger"], "layer": null}, "raw": "<per-card:hushbringer_creature_etb_die_no_trigger>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Blood Artist", "oracle_text": "Whenever this creature or another creature dies, target player loses 1 life and you gain 1 life.", "type_line": "Creature — Vampire", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Blood Artist", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "self_and_another", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "intervening_if": null, "raw": "whenever this creature or another creature dies, target player loses 1 life and you gain 1 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func hushPerm(t *testing.T, gs *GameState, seat int, name string, pow, tough int, types ...string) *Permanent {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(hushRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	p := addBattlefieldWithAST(gs, seat, name, pow, tough, ast, types...)
	RegisterReplacementsForPermanent(gs, p)
	return p
}

func hushGame() *GameState {
	gs := NewGameState(4, rand.New(rand.NewSource(55)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	for s := range gs.Seats {
		for i := 0; i < 5; i++ {
			gs.Seats[s].Library = append(gs.Seats[s].Library, &Card{Name: "Wastes", Owner: s, Types: []string{"land"}})
		}
	}
	return gs
}

func TestHushbringer_DyingTriggersNothing(t *testing.T) {
	gs := hushGame()
	hushPerm(t, gs, 1, "Hushbringer", 1, 2, "creature", "faerie")
	solemn := hushPerm(t, gs, 0, "Solemn Simulacrum", 2, 2, "artifact", "creature", "golem")
	SacrificePermanent(gs, solemn, "activation_cost")
	DrainStack(gs)
	if n := len(gs.Seats[0].Hand); n != 0 {
		t.Fatalf("Hushbringer: Solemn Simulacrum's dies trigger should not fire; hand=%d", n)
	}
}

// Sibling (not on the benchmark): Blood Artist's "whenever Blood Artist
// or another creature dies" doesn't trigger either; without Hushbringer it
// does.
func TestHushbringer_BloodArtistObserverStopped(t *testing.T) {
	for _, hush := range []bool{true, false} {
		gs := hushGame()
		if hush {
			hushPerm(t, gs, 1, "Hushbringer", 1, 2, "creature", "faerie")
		}
		hushPerm(t, gs, 2, "Blood Artist", 0, 1, "creature", "vampire")
		bear := addBattlefield(gs, 3, "Grizzly Bears", 2, 2, "creature")
		life := gs.Seats[2].Life
		DestroyPermanent(gs, bear, nil)
		DrainStack(gs)
		gained := gs.Seats[2].Life - life
		if hush && gained != 0 {
			t.Fatalf("with Hushbringer, Blood Artist should not trigger (gained %d)", gained)
		}
		if !hush && gained != 1 {
			t.Fatalf("without Hushbringer, Blood Artist should trigger (gained %d)", gained)
		}
	}
}
