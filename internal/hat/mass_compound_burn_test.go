package hat

// Burn Down the House exports as a Choice once the reader accepts its
// compound mass subject ("each creature and each planeswalker", rewritten
// by astload's modal_mass_riders.go): its first mode damages the
// planeswalker too. Row from this PR's candidate export (not yet live).

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestCompound_BurnDownTheHouseHitsPlaneswalkers(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(burnDownRow))
	if err != nil {
		t.Fatal(err)
	}
	gs := modeSetGame(t, &pickModeHat{mode: 0})
	ogre := modeSetPerm(gs, 2, "Ogre", []string{"creature", "ogre"}, 3, 3)
	pw := modeSetPerm(gs, 3, "Planeswalker", []string{"planeswalker"}, 0, 0)
	gameengine.AddMana(gs, gs.Seats[0], "R", 2, "test")
	gameengine.AddMana(gs, gs.Seats[0], "C", 3, "test")
	modeSetCast(t, gs, c, "Burn Down the House", "{3}{R}{R}", 5, []string{"sorcery"})
	if modeSetOnBF(gs, ogre) || modeSetOnBF(gs, pw) {
		t.Errorf("'5 damage to each creature and each planeswalker': ogre alive=%v, planeswalker alive=%v", modeSetOnBF(gs, ogre), modeSetOnBF(gs, pw))
	}
}

const burnDownRow = `{"name": "Burn Down the House", "oracle_text": "Choose one —\n• Burn Down the House deals 5 damage to each creature and each planeswalker.\n• Create three 1/1 red Devil creature tokens with \"When this token dies, it deals 1 damage to any target.\" They gain haste until end of turn.", "type_line": "Sorcery", "mana_cost": "{3}{R}{R}", "cmc": 5.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Burn Down the House", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "Damage", "kind": "damage", "amount": 5, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, {"__ast_type__": "CreateToken", "kind": "create_token", "count": 3, "pt": [1, 1], "types": ["devil"], "color": ["R"], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}], "pick": 1, "or_more": false}], "layer": null}, "raw": "choose one — • ~ deals 5 damage to each creature and each planeswalker. ; • create three 1/1 red devil creature tokens with \"when this token dies, it deals 1 damage to any target.\""}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "pronoun_grant_multi", "args": ["haste"], "layer": null}, "raw": "they gain haste until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
