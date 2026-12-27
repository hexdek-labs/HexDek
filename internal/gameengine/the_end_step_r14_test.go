package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Verbatim prod row.
const lightningSkelementalRow = `{"name": "Lightning Skelemental", "oracle_text": "Trample, haste\nWhenever this creature deals combat damage to a player, that player discards two cards.\nAt the beginning of the end step, sacrifice this creature.", "type_line": "Creature — Elemental Skeleton", "mana_cost": "{B}{R}{R}", "cmc": 3.0, "colors": ["B", "R"], "ast": {"__ast_type__": "CardAST", "name": "Lightning Skelemental", "abilities": [{"__ast_type__": "Keyword", "name": "trample", "args": [], "raw": "trample"}, {"__ast_type__": "Keyword", "name": "haste", "args": [], "raw": "haste"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "combat_damage_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Discard", "kind": "discard", "count": 2, "target": {"__ast_type__": "Filter", "base": "that_player", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "chosen_by": "discarder"}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature deals combat damage to a player, that player discards two cards"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "controller"}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of the end step, sacrifice this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

// Tape r14 g1304 T38-T41: Lightning Skelemental ("At the beginning of the
// end step, sacrifice this creature") came back with Living Death on
// another player's turn and was not sacrificed at the T38, T39 or T40 end
// steps; only at its controller's own end step on T41. "The end step" is
// every end step.
func TestLightningSkelementalR14_SacrificedAtAnotherPlayersEndStep(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(lightningSkelementalRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Lightning Skelemental")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 38, 2, "ending", "end"
	skel := addBattlefieldWithAST(gs, 0, "Lightning Skelemental", 6, 1, ast, "creature", "elemental", "skeleton")
	FirePhaseTriggers(gs, "ending", "end")
	DrainStack(gs)
	for _, p := range gs.Seats[0].Battlefield {
		if p == skel {
			t.Fatal("Lightning Skelemental survived S2's end step")
		}
	}
}
