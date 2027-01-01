package hat

// A modal spell's mass mode printed with a rider ("each creature without
// flying", "each creature you don't control") hit every creature once the
// spell became a Choice: the exporter keeps only the noun. astload's
// modal_mass_riders.go now writes the rider back, and the engine's filter
// matcher reads "without_flying". Rows from the candidate export (not yet
// live); four seats.

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

func massRiderCorpus(t *testing.T) *astload.Corpus {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(massRiderRows))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// Hurly-Burly's first mode spares the flyer.
func TestMassRider_HurlyBurlyWithoutFlying(t *testing.T) {
	gs := modeSetGame(t, &GreedyHat{})
	ground := modeSetPerm(gs, 2, "Goblin", []string{"creature", "goblin"}, 1, 1)
	flyer := modeSetPerm(gs, 3, "Bird", []string{"creature", "bird"}, 1, 1)
	addKeyword(flyer, "flying")
	gameengine.AddMana(gs, gs.Seats[0], "R", 1, "test")
	gameengine.AddMana(gs, gs.Seats[0], "C", 1, "test")
	modeSetCast(t, gs, massRiderCorpus(t), "Hurly-Burly", "{1}{R}", 2, []string{"sorcery"})
	if modeSetOnBF(gs, ground) == modeSetOnBF(gs, flyer) {
		t.Errorf("one mode should hit exactly one of them: goblin alive=%v, bird alive=%v", modeSetOnBF(gs, ground), modeSetOnBF(gs, flyer))
	}
}

// Artistic Process's sweep mode spares its caster's creatures (not on the
// benchmark).
func TestMassRider_ArtisticProcessSparesOwnCreatures(t *testing.T) {
	gs := modeSetGame(t, &secondModeHatMR{})
	mine := modeSetPerm(gs, 0, "Bear", []string{"creature", "bear"}, 2, 2)
	theirs := modeSetPerm(gs, 2, "Goblin", []string{"creature", "goblin"}, 2, 2)
	gameengine.AddMana(gs, gs.Seats[0], "R", 2, "test")
	gameengine.AddMana(gs, gs.Seats[0], "U", 1, "test")
	gameengine.AddMana(gs, gs.Seats[0], "C", 2, "test")
	modeSetCast(t, gs, massRiderCorpus(t), "Artistic Process", "{3}{U}{R}", 5, []string{"sorcery"})
	if !modeSetOnBF(gs, mine) || modeSetOnBF(gs, theirs) {
		t.Errorf("'2 damage to each creature you don't control': own bear alive=%v, goblin alive=%v", modeSetOnBF(gs, mine), modeSetOnBF(gs, theirs))
	}
}

type secondModeHatMR struct{ GreedyHat }

func (*secondModeHatMR) ChooseMode(_ *gameengine.GameState, _ int, modes []gameast.Effect) int {
	if len(modes) > 1 {
		return 1
	}
	return 0
}

const massRiderRows = `{"name": "Artistic Process", "oracle_text": "Choose one —\n• Artistic Process deals 6 damage to target creature.\n• Artistic Process deals 2 damage to each creature you don't control.\n• Create a 3/3 blue and red Elemental creature token with flying. It gains haste until end of turn.", "type_line": "Sorcery", "mana_cost": "{3}{R}{R}", "cmc": 5.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Artistic Process", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "Damage", "kind": "damage", "amount": 6, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, {"__ast_type__": "Damage", "kind": "damage", "amount": 2, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["create a 3/3 blue and red elemental creature token with flying. it gains haste until end of turn"], "layer": null}], "pick": 1, "or_more": false}], "layer": null}, "raw": "choose one — • ~ deals 6 damage to target creature. ; • ~ deals 2 damage to each creature you don't control. ; • create a 3/3 blue and red elemental creature token with flying. it gains haste until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Hurly-Burly", "oracle_text": "Choose one —\n• Hurly-Burly deals 1 damage to each creature without flying.\n• Hurly-Burly deals 1 damage to each creature with flying.", "type_line": "Sorcery", "mana_cost": "{1}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Hurly-Burly", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "pick": 1, "or_more": false}], "layer": null}, "raw": "choose one — • ~ deals 1 damage to each creature without flying. ; • ~ deals 1 damage to each creature with flying"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
