package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r5 g403/g406: Idol of Oblivion's "{T}: Draw a card. Activate only if
// you created a token this turn." drew twelve cards on turns with no token.
// Verbatim prod AST row.
const idolRow = `{"name": "Idol of Oblivion", "oracle_text": "{T}: Draw a card. Activate only if you created a token this turn.\n{8}, {T}, Sacrifice this artifact: Create a 10/10 colorless Eldrazi creature token.", "type_line": "Artifact", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Idol of Oblivion", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{t}: draw a card"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "activation_restriction", "args": ["activate only if you created a token this turn"], "layer": null}, "raw": "activate only if you created a token this turn"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{8}", "generic": 8, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [10, 10], "types": ["colorless", "eldrazi"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "{8}, {t}, sacrifice this artifact: create a 10/10 colorless eldrazi creature token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestIdolOfOblivion_NeedsATokenThisTurn(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(idolRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get("Idol of Oblivion")
	if !ok {
		t.Fatal("no row")
	}
	gs := NewGameState(2, rand.New(rand.NewSource(3)), nil)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	for i := 0; i < 5; i++ {
		gs.Seats[0].Library = append(gs.Seats[0].Library, &Card{Name: "Library Card", Owner: 0})
	}
	idol := addBattlefieldWithAST(gs, 0, "Idol of Oblivion", 0, 0, ast, "artifact")
	if ActivationLimitAllows(gs, idol, 0) {
		t.Fatal("Idol of Oblivion's draw is activatable with no token created this turn")
	}
	if err := ActivateAbility(gs, 0, idol, 0, nil); err == nil {
		t.Fatal("ActivateAbility accepted Idol of Oblivion's draw with no token created this turn")
	}
	CreateCreatureToken(gs, 0, "Eldrazi Spawn", []string{"creature", "eldrazi", "spawn"}, 0, 1)
	if !ActivationLimitAllows(gs, idol, 0) {
		t.Fatal("Idol of Oblivion's draw is still refused after a token was created this turn")
	}
}
