package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// #1292 — Master of Diversion: "Whenever this creature attacks, tap target
// creature defending player controls." "Defending player controls" was
// dropped, so the trigger tapped any creature — another opponent's, or
// its controller's own. Row is the verbatim prod ast_dataset.jsonl entry
// (2026-12-23 export).
const masterOfDiversionRow = `{"name": "Master of Diversion", "oracle_text": "Whenever this creature attacks, tap target creature defending player controls.", "type_line": "Creature — Human Scout", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Master of Diversion", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "TapEffect", "kind": "tap", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature attacks, tap target creature defending player controls"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestDefendingPlayer_MasterOfDiversionTapsDefendersCreature(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(masterOfDiversionRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Master of Diversion")
	for seed := int64(1); seed <= 8; seed++ {
		gs := NewGameState(3, rand.New(rand.NewSource(seed)), nil)
		gs.Turn, gs.Active = 3, 0
		master := addBattlefieldWithAST(gs, 0, "Master of Diversion", 2, 2, ast, "creature", "human", "scout")
		mine := addBattlefield(gs, 0, "Serra Angel", 4, 4, "creature")
		defender := addBattlefield(gs, 1, "Grizzly Bears", 2, 2, "creature")
		other := addBattlefield(gs, 2, "Craw Wurm", 6, 4, "creature")
		setPermFlag(master, flagAttacking, true)
		SetAttackerDefender(master, 1)
		var trig *gameast.Triggered
		for _, ab := range ast.Abilities {
			if tr, ok := ab.(*gameast.Triggered); ok {
				trig = tr
			}
		}
		PushTriggeredAbilityNode(gs, master, trig)
		DrainStack(gs)
		if !defender.Tapped || other.Tapped || mine.Tapped {
			t.Errorf("seed %d: tapped defender=%v other-opponent=%v own=%v, want only the defending player's creature",
				seed, defender.Tapped, other.Tapped, mine.Tapped)
		}
	}
}
