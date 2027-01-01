package hat

// A fixed "choose one" modal spell exported as a Choice (the shape the
// exporter moves the text-bodied modal spells to) let a simple player aim
// its first legal mode at its own board: Rain of Rust destroyed its
// caster's artifact while an opponent's land was the other choice. Modes
// that do something useful now come first. The row is Rain of Rust from a
// candidate export with that exporter change (not yet live); four seats.

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestFixedPick_RainOfRustChoiceSkipsOwnArtifact(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(rainChoiceRow))
	if err != nil {
		t.Fatal(err)
	}
	gs := modeSetGame(t, &GreedyHat{})
	mine := modeSetPerm(gs, 0, "My Relic", []string{"artifact"}, 0, 0)
	field := modeSetPerm(gs, 2, "Field", []string{"land"}, 0, 0)
	gameengine.AddMana(gs, gs.Seats[0], "R", 2, "test")
	gameengine.AddMana(gs, gs.Seats[0], "C", 3, "test")
	modeSetCast(t, gs, corpus, "Rain of Rust", "{3}{R}{R}", 5, []string{"instant"})
	if !modeSetOnBF(gs, mine) {
		t.Errorf("destroyed its caster's own artifact")
	}
	if modeSetOnBF(gs, field) {
		t.Errorf("the opponent's land survived")
	}
}

// The same Choice-shaped Rain of Rust entwines when its caster can pay.
func TestFixedPick_RainOfRustChoiceEntwines(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(rainChoiceRow))
	if err != nil {
		t.Fatal(err)
	}
	gs := modeSetGame(t, NewYggdrasilHat(nil, 0))
	relic := modeSetPerm(gs, 3, "Relic", []string{"artifact"}, 0, 0)
	field := modeSetPerm(gs, 2, "Field", []string{"land"}, 0, 0)
	gameengine.AddMana(gs, gs.Seats[0], "R", 3, "test")
	gameengine.AddMana(gs, gs.Seats[0], "C", 6, "test")
	modeSetCast(t, gs, corpus, "Rain of Rust", "{3}{R}{R}", 5, []string{"instant"})
	if modeSetOnBF(gs, relic) || modeSetOnBF(gs, field) {
		t.Errorf("entwined Rain of Rust left relic=%v field=%v", modeSetOnBF(gs, relic), modeSetOnBF(gs, field))
	}
	if got := gameengine.EnsureTypedPool(gs.Seats[0]).Total(); got != 0 {
		t.Errorf("pool %d, want 0 (entwine paid)", got)
	}
}

const rainChoiceRow = `{"name": "Rain of Rust", "oracle_text": "Choose one —\n• Destroy target artifact.\n• Destroy target land.\nEntwine {3}{R} (Choose both if you pay the entwine cost.)", "type_line": "Instant", "mana_cost": "{3}{R}{R}", "cmc": 5.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Rain of Rust", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "land", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "pick": 1, "or_more": false}], "layer": null}, "raw": "choose one — • destroy target artifact. ; • destroy target land"}, {"__ast_type__": "Keyword", "name": "entwine", "args": ["{3}{r}"], "raw": "entwine {3}{r}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
