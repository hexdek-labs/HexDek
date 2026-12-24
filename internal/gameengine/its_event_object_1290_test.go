package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1290 (remainder) — "whenever another creature you control dies, you
// gain life equal to its toughness": "its" is the creature that died, but
// the death-observer dispatch recorded no event object, so the amount had
// nothing to read and stayed 0. Row is the verbatim prod ast_dataset.jsonl
// entry (2026-12-23 export).
const southWindAvatarRow = `{"name": "South Wind Avatar", "oracle_text": "Deathtouch\nWhenever another creature you control dies, you gain life equal to its toughness.\nWhenever you gain life, each opponent loses 1 life.", "type_line": "Creature — Snake Spirit Avatar", "mana_cost": "{3}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "South Wind Avatar", "abilities": [{"__ast_type__": "Keyword", "name": "deathtouch", "args": [], "raw": "deathtouch"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "another_creature_dies", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "GainLife", "kind": "gain_life", "amount": "var", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever another creature you control dies, you gain life equal to its toughness"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "gain_life", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "opponent", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you gain life, each opponent loses 1 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestVarAmount_SouthWindAvatarGainsDeadCreaturesToughness(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(southWindAvatarRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("South Wind Avatar")
	gs := sbGame(t)
	addBattlefieldWithAST(gs, 0, "South Wind Avatar", 4, 4, ast, "creature", "avatar")
	wall := addBattlefield(gs, 0, "Wall of Wood", 0, 5, "creature", "wall")
	DestroyPermanent(gs, wall, nil)
	DrainStack(gs)
	// +5 from the Wall's toughness; the Avatar's second ability then
	// drains the opponent for 1.
	if got := gs.Seats[0].Life; got != 25 {
		t.Errorf("life %d, want 25 (gain the dead Wall's toughness 5)", got)
	}
}
