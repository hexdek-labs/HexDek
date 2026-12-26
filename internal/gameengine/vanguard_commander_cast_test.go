package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r12 g1102: King of the Oathbreakers had been cast from the command
// zone once and Vanguard of the Restless's "Spirits you control get +1/+1
// for each time you've cast your commander from the command zone this
// game" never applied. Verbatim prod row.
const vanguardRow = `{"name": "Vanguard of the Restless", "oracle_text": "Flying\nSpirits you control get +1/+1 for each time you've cast your commander from the command zone this game.\nWhenever a Spirit you control enters, you may pay {2}{W}. If you do, return this card from your graveyard to the battlefield.", "type_line": "Creature — Spirit Knight", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Vanguard of the Restless", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["spirits you control get +1/+1 for each time you've cast your commander from the command zone this game"], "layer": null}, "raw": "spirits you control get +1/+1 for each time you've cast your commander from the command zone this game"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "tribe_you_control_etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "paid_optional_cost", "args": ["pay {2}{w}"]}, "body": {"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "any_graveyard", "destination": "battlefield", "controller": "you", "with_modifications": []}, "else_body": null}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a spirit you control enters, you may pay {2}{w}. if you do, return this card from your graveyard to the battlefield"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestVanguardOfTheRestless_CommanderCastAnthem(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(vanguardRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Vanguard of the Restless")
	if !ok {
		t.Fatal("no Vanguard row")
	}
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active = 41, 0
	if gs.Seats[0].CommanderCastCounts == nil {
		gs.Seats[0].CommanderCastCounts = map[string]int{}
	}
	gs.Seats[0].CommanderCastCounts["King of the Oathbreakers"] = 1
	vanguard := addBattlefield(gs, 0, "Vanguard of the Restless", 3, 1, "creature", "spirit", "soldier")
	vanguard.Card.AST = ast
	spirit := addBattlefield(gs, 0, "Spirit Token", 1, 1, "token", "creature", "spirit")
	bear := addBattlefield(gs, 0, "Bear", 2, 2, "creature", "bear")
	foe := addBattlefield(gs, 1, "Opposing Spirit", 1, 1, "creature", "spirit")
	RegisterContinuousEffectsForPermanent(gs, vanguard)
	gs.InvalidateCharacteristicsCache()
	if p, tg := gs.PowerOf(spirit), gs.ToughnessOf(spirit); p != 2 || tg != 2 {
		t.Fatalf("Spirit token is %d/%d after one commander cast, want 2/2", p, tg)
	}
	if gs.PowerOf(bear) != 2 {
		t.Fatalf("a non-Spirit got the anthem (%d power)", gs.PowerOf(bear))
	}
	if gs.PowerOf(foe) != 1 {
		t.Fatalf("an opponent's Spirit got the anthem (%d power)", gs.PowerOf(foe))
	}
	gs.Seats[0].CommanderCastCounts["King of the Oathbreakers"] = 3
	gs.InvalidateCharacteristicsCache()
	if p := gs.PowerOf(spirit); p != 4 {
		t.Fatalf("Spirit token power %d after three commander casts, want 4", p)
	}
}
