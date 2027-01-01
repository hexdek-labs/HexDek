package hat

// Named modes ("Attack — Create a 2/2 white Knight creature token.") kept
// their name in the exported mode text ("attack - create ..."), so the mode
// parsed as untyped text and did nothing; Megaton's Fate was an inert
// per-card placeholder. Rows from this PR's candidate export (not yet
// live); four seats.

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

func namedModeCorpus(t *testing.T) *astload.Corpus {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(namedModeRows))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestNamedMode_BattleMenuAttackMakesAKnight(t *testing.T) {
	gs := modeSetGame(t, &pickModeHat{mode: 0})
	before := len(gs.Seats[0].Battlefield)
	gameengine.AddMana(gs, gs.Seats[0], "W", 1, "test")
	gameengine.AddMana(gs, gs.Seats[0], "C", 1, "test")
	modeSetCast(t, gs, namedModeCorpus(t), "Battle Menu", "{1}{W}", 2, []string{"instant"})
	if got := len(gs.Seats[0].Battlefield) - before; got != 1 {
		t.Errorf("Attack mode made %d permanents, want a 2/2 Knight", got)
	}
}

// Megaton's Fate (not on the benchmark): Disarm destroys the artifact.
func TestNamedMode_MegatonsFateDisarm(t *testing.T) {
	gs := modeSetGame(t, &pickModeHat{mode: 0})
	relic := modeSetPerm(gs, 2, "Relic", []string{"artifact"}, 0, 0)
	gameengine.AddMana(gs, gs.Seats[0], "R", 1, "test")
	gameengine.AddMana(gs, gs.Seats[0], "C", 2, "test")
	modeSetCast(t, gs, namedModeCorpus(t), "Megaton's Fate", "{2}{R}", 3, []string{"sorcery"})
	if modeSetOnBF(gs, relic) {
		t.Errorf("Disarm left the artifact")
	}
}

const namedModeRows = `{"name": "Megaton's Fate", "oracle_text": "Choose one —\n• Disarm — Destroy target artifact. Create four Treasure tokens.\n• Detonate — Megaton's Fate deals 8 damage to each creature. Each player gets four rad counters.", "type_line": "Sorcery", "mana_cost": "{5}{R}", "cmc": 6.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Megaton's Fate", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "Modification", "kind": "destroy_effect", "args": ["destroy target artifact. create four treasure tokens"], "layer": null}, {"__ast_type__": "Modification", "kind": "damage_effect", "args": ["~ deals 8 damage to each creature. each player gets four rad counters"], "layer": null}], "pick": 1, "or_more": false}], "layer": null}, "raw": "choose one — • disarm - destroy target artifact. create four treasure tokens. ; • detonate - ~ deals 8 damage to each creature. each player gets four rad counters"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Battle Menu", "oracle_text": "Choose one —\n• Attack — Create a 2/2 white Knight creature token.\n• Ability — Target creature gets +0/+4 until end of turn.\n• Magic — Destroy target creature with power 4 or greater.\n• Item — You gain 4 life.", "type_line": "Instant", "mana_cost": "{1}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Battle Menu", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [2, 2], "types": ["white", "knight"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, {"__ast_type__": "Buff", "kind": "buff", "power": 0, "toughness": 4, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 4, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "pick": 1, "or_more": false}], "layer": null}, "raw": "choose one — • attack - create a 2/2 white knight creature token. ; • ability - target creature gets +0/+4 until end of turn. ; • magic - destroy target creature with power 4 or greater. ; • item - you gain 4 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
