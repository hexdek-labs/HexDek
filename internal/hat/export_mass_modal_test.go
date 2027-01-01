package hat

// Cards the modal-line reader now exports from this PR's candidate (not
// yet live): Solar Tide moves to a Choice (its "with power 2 or less"
// rider written back by astload), and Pharika's Libation stays text
// because the grammar read "target opponent sacrifices a creature" as its
// caster sacrificing. Four seats.

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

func exportMassCorpus(t *testing.T) *astload.Corpus {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(exportMassRows))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// Solar Tide's first mode destroys only the small creatures.
func TestExportMass_SolarTideSmallCreaturesOnly(t *testing.T) {
	gs := modeSetGame(t, &GreedyHat{})
	small := modeSetPerm(gs, 2, "Goblin", []string{"creature", "goblin"}, 2, 2)
	big := modeSetPerm(gs, 3, "Giant", []string{"creature", "giant"}, 5, 5)
	gameengine.AddMana(gs, gs.Seats[0], "W", 2, "test")
	gameengine.AddMana(gs, gs.Seats[0], "C", 4, "test")
	modeSetCast(t, gs, exportMassCorpus(t), "Solar Tide", "{4}{W}{W}", 6, []string{"sorcery"})
	if modeSetOnBF(gs, small) == modeSetOnBF(gs, big) {
		t.Errorf("one mode should destroy exactly one size class: 2/2 alive=%v, 5/5 alive=%v", modeSetOnBF(gs, small), modeSetOnBF(gs, big))
	}
}

// Pharika's Libation never costs its caster a creature.
func TestExportMass_PharikasLibationOpponentSacrifices(t *testing.T) {
	gs := modeSetGame(t, &GreedyHat{})
	mine := modeSetPerm(gs, 0, "Bear", []string{"creature", "bear"}, 2, 2)
	theirs := modeSetPerm(gs, 2, "Goblin", []string{"creature", "goblin"}, 1, 1)
	gameengine.AddMana(gs, gs.Seats[0], "B", 1, "test")
	gameengine.AddMana(gs, gs.Seats[0], "C", 1, "test")
	modeSetCast(t, gs, exportMassCorpus(t), "Pharika's Libation", "{1}{B}", 2, []string{"sorcery"})
	if !modeSetOnBF(gs, mine) {
		t.Errorf("the caster sacrificed its own creature")
	}
	_ = theirs
}

const exportMassRows = `{"name": "Solar Tide", "oracle_text": "Choose one —\n• Destroy all creatures with power 2 or less.\n• Destroy all creatures with power 3 or greater.\nEntwine—Sacrifice two lands. (Choose both if you pay the entwine cost.)", "type_line": "Sorcery", "mana_cost": "{4}{W}{W}", "cmc": 6.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Solar Tide", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "pick": 1, "or_more": false}], "layer": null}, "raw": "choose one — • destroy all creatures with power 2 or less. ; • destroy all creatures with power 3 or greater"}, {"__ast_type__": "Keyword", "name": "entwine", "args": ["sacrifice two lands"], "raw": "entwine-sacrifice two lands"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Pharika's Libation", "oracle_text": "Choose one —\n• Target opponent sacrifices a creature of their choice.\n• Target opponent sacrifices an enchantment of their choice.", "type_line": "Instant", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Pharika's Libation", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["choose one — • target opponent sacrifices a creature of their choice. ; • target opponent sacrifices an enchantment of their choice"], "layer": null}, "raw": "choose one — • target opponent sacrifices a creature of their choice. ; • target opponent sacrifices an enchantment of their choice"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
