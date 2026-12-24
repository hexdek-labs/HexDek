package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1322 — Changeling Outcast: "This creature can't block and can't be
// blocked." (exported as the static kind combat_isolated, which nothing
// read): it blocked in tape g101. Row is the verbatim prod
// ast_dataset.jsonl entry (2026-12-23 export).
const changelingOutcastRow = `{"name": "Changeling Outcast", "oracle_text": "Changeling (This card is every creature type.)\nThis creature can't block and can't be blocked.", "type_line": "Creature — Shapeshifter", "mana_cost": "{B}", "cmc": 1.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Changeling Outcast", "abilities": [{"__ast_type__": "Keyword", "name": "changeling", "args": [], "raw": "changeling"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "combat_isolated", "args": [], "layer": null}, "raw": "this creature can't block and can't be blocked"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestCombatIsolated_ChangelingOutcastNeitherBlocksNorIsBlocked(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(changelingOutcastRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Changeling Outcast")
	gs := sbGame(t)
	outcast := addBattlefieldWithAST(gs, 0, "Changeling Outcast", 1, 1, ast, "creature", "shapeshifter")
	attacker := addBattlefield(gs, 1, "Grizzly Bears", 2, 2, "creature")
	blocker := addBattlefield(gs, 1, "Hill Giant", 3, 3, "creature")
	if CanBlockGS(gs, attacker, outcast) {
		t.Errorf("Changeling Outcast can block")
	}
	if CanBlockGS(gs, outcast, blocker) {
		t.Errorf("Changeling Outcast can be blocked")
	}
	if !CanBlockGS(gs, attacker, addBattlefield(gs, 0, "Wall", 0, 4, "creature")) {
		t.Errorf("an ordinary creature can't block (over-broad)")
	}
}
