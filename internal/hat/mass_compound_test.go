package hat

// Compound mass subjects in modal spells (astload modal_mass_riders.go):
// "all non-Dragon creatures" (exported with base "non"), "each creature
// and each planeswalker" and "all artifacts and enchantments" (exported as
// the first type only). Rows from a candidate export that moves these
// spells from text to a Choice (not yet live); four seats.

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

func compoundCorpus(t *testing.T) *astload.Corpus {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(compoundRows))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

type pickModeHat struct {
	GreedyHat
	mode int
}

func (h *pickModeHat) ChooseMode(_ *gameengine.GameState, _ int, modes []gameast.Effect) int {
	if h.mode < len(modes) {
		return h.mode
	}
	return 0
}

// Crux of Fate's second mode destroys the non-Dragons and spares the Dragon.
func TestCompound_CruxOfFateNonDragons(t *testing.T) {
	gs := modeSetGame(t, &pickModeHat{mode: 1})
	dragon := modeSetPerm(gs, 2, "Drake Lord", []string{"creature", "dragon"}, 4, 4)
	ogre := modeSetPerm(gs, 3, "Ogre", []string{"creature", "ogre"}, 3, 3)
	gameengine.AddMana(gs, gs.Seats[0], "B", 2, "test")
	gameengine.AddMana(gs, gs.Seats[0], "C", 3, "test")
	modeSetCast(t, gs, compoundCorpus(t), "Crux of Fate", "{3}{B}{B}", 5, []string{"sorcery"})
	if !modeSetOnBF(gs, dragon) || modeSetOnBF(gs, ogre) {
		t.Errorf("'destroy all non-Dragon creatures': dragon alive=%v, ogre alive=%v", modeSetOnBF(gs, dragon), modeSetOnBF(gs, ogre))
	}
}

// Cleansing Nova's second mode destroys the enchantment as well as the
// artifact (not on the benchmark).
func TestCompound_CleansingNovaArtifactsAndEnchantments(t *testing.T) {
	gs := modeSetGame(t, &pickModeHat{mode: 1})
	relic := modeSetPerm(gs, 2, "Relic", []string{"artifact"}, 0, 0)
	glyph := modeSetPerm(gs, 3, "Glyph", []string{"enchantment"}, 0, 0)
	gameengine.AddMana(gs, gs.Seats[0], "W", 2, "test")
	gameengine.AddMana(gs, gs.Seats[0], "C", 3, "test")
	modeSetCast(t, gs, compoundCorpus(t), "Cleansing Nova", "{3}{W}{W}", 5, []string{"sorcery"})
	if modeSetOnBF(gs, relic) || modeSetOnBF(gs, glyph) {
		t.Errorf("'destroy all artifacts and enchantments': relic alive=%v, glyph alive=%v", modeSetOnBF(gs, relic), modeSetOnBF(gs, glyph))
	}
}

const compoundRows = `{"name": "Crux of Fate", "oracle_text": "Choose one —\n• Destroy all Dragon creatures.\n• Destroy all non-Dragon creatures.", "type_line": "Sorcery", "mana_cost": "{3}{B}{B}", "cmc": 5.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Crux of Fate", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "dragon", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "non", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "pick": 1, "or_more": false}], "layer": null}, "raw": "choose one — • destroy all dragon creatures. ; • destroy all non-dragon creatures"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Cleansing Nova", "oracle_text": "Choose one —\n• Destroy all creatures.\n• Destroy all artifacts and enchantments.", "type_line": "Sorcery", "mana_cost": "{3}{W}{W}", "cmc": 5.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Cleansing Nova", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "pick": 1, "or_more": false}], "layer": null}, "raw": "choose one — • destroy all creatures. ; • destroy all artifacts and enchantments"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Brotherhood's End", "oracle_text": "Choose one —\n• Brotherhood's End deals 3 damage to each creature and each planeswalker.\n• Destroy all artifacts with mana value 3 or less.", "type_line": "Sorcery", "mana_cost": "{1}{R}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Brotherhood's End", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "Damage", "kind": "damage", "amount": 3, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "pick": 1, "or_more": false}], "layer": null}, "raw": "choose one — • ~ deals 3 damage to each creature and each planeswalker. ; • destroy all artifacts with mana value 3 or less"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
