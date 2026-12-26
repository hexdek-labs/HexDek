package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r14 g1302 #455: Puresteel Paladin (no flying or reach) blocked King
// of the Oathbreakers. King's prod AST is a single <long-tail> placeholder,
// so its printed Flying was lost. Verbatim prod rows.
const longTailKeywordRows = `{"name": "King of the Oathbreakers", "oracle_text": "Flying\nWhenever King of the Oathbreakers or another Spirit you control becomes the target of a spell, it phases out. (Treat it and anything attached to it as though they don't exist until your next turn.)\nWhenever King of the Oathbreakers or another Spirit you control phases in, create a tapped 1/1 white Spirit creature token with flying.", "type_line": "Legendary Creature — Spirit Noble", "mana_cost": "{2}{W}{B}", "cmc": 4.0, "colors": ["B", "W"], "ast": {"__ast_type__": "CardAST", "name": "King of the Oathbreakers", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["king_of_the_oathbreakers"], "layer": null}, "raw": "<long-tail:king_of_the_oathbreakers>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Puresteel Paladin", "oracle_text": "Whenever an Equipment you control enters, you may draw a card.\nMetalcraft — Equipment you control have equip {0} as long as you control three or more artifacts.", "type_line": "Creature — Human Knight", "mana_cost": "{W}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Puresteel Paladin", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "tribe_you_control_etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an equipment you control enters, you may draw a card"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "metalcraft", "args": []}, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["metalcraft", "condition_only", "equipment you control have equip {0} as long as you control three or more artifacts"], "layer": null}, "raw": "metalcraft - equipment you control have equip {0} as long as you control three or more artifacts"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestLongTailKeywords_KingOfTheOathbreakersFlies(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(longTailKeywordRows))
	if err != nil {
		t.Fatal(err)
	}
	kingAST, _ := corpus.Get("King of the Oathbreakers")
	palAST, _ := corpus.Get("Puresteel Paladin")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 18, 0, "combat", "declare_blockers"
	king := addBattlefield(gs, 0, "King of the Oathbreakers", 2, 3, "legendary", "creature", "spirit", "noble")
	king.Card.AST = kingAST
	paladin := addBattlefield(gs, 3, "Puresteel Paladin", 2, 2, "creature", "human", "knight")
	paladin.Card.AST = palAST
	gs.InvalidateCharacteristicsCache()
	if !gs.HasKeywordOf(king, "flying") {
		t.Fatal("King of the Oathbreakers has no flying")
	}
	if CanBlockGS(gs, king, paladin) {
		t.Fatal("Puresteel Paladin (no flying or reach) can block King of the Oathbreakers")
	}
}
