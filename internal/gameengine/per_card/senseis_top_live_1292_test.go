package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1292 — Sensei's Divining Top through the live activation path. The
// handler was written for an older three-ability text: "{T}: Draw, then
// put on top" returned early because the engine had already tapped Top
// to pay the cost, and the "{1}: look" ability tapped Top. Verbatim prod
// ast_dataset.jsonl row (2026-12-23 export).
const senseisTopRow = `{"name": "Sensei's Divining Top", "oracle_text": "{1}: Look at the top three cards of your library, then put them back in any order.\n{T}: Draw a card, then put this artifact on top of its owner's library.", "type_line": "Artifact", "mana_cost": "{1}", "cmc": 1.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Sensei's Divining Top", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "LookAt", "kind": "look_at", "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "zone": "library_top_n", "count": 1}, "timing_restriction": null, "raw": "{1}: look at the top three cards of your library, then put them back in any order"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["draw a card, then put this artifact on top of its owner's library"], "layer": null}, "timing_restriction": null, "raw": "{t}: draw a card, then put this artifact on top of its owner's library"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func senseisTop(t *testing.T, gs *gameengine.GameState) *gameengine.Permanent {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(senseisTopRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Sensei's Divining Top")
	top := addPerm(gs, 0, "Sensei's Divining Top", "artifact")
	top.Card.AST = ast
	gs.Active = 0
	return top
}

func TestSenseisTop_LiveTapDrawsAndGoesOnTop(t *testing.T) {
	gs := newGame(t, 2)
	top := senseisTop(t, gs)
	addLibrary(gs, 0, "a", "b", "c")
	hand := len(gs.Seats[0].Hand)
	if err := gameengine.ActivateAbility(gs, 0, top, 1, nil); err != nil {
		t.Fatal(err)
	}
	gameengine.DrainStack(gs)
	if got := len(gs.Seats[0].Hand) - hand; got != 1 {
		t.Errorf("drew %d, want 1", got)
	}
	lib := gs.Seats[0].Library
	if len(lib) == 0 || lib[0] != top.Card {
		t.Errorf("Top is not on top of the library")
	}
}

func TestSenseisTop_LiveLookDoesNotTap(t *testing.T) {
	gs := newGame(t, 2)
	top := senseisTop(t, gs)
	addLibrary(gs, 0, "a", "b", "c", "d")
	p := gameengine.EnsureTypedPool(gs.Seats[0])
	*p = gameengine.ColoredManaPool{Any: 1}
	gs.Seats[0].ManaPool = 1
	if err := gameengine.ActivateAbility(gs, 0, top, 0, nil); err != nil {
		t.Fatal(err)
	}
	gameengine.DrainStack(gs)
	if top.Tapped {
		t.Errorf("the {1} look ability tapped Top")
	}
	if got := len(gs.Seats[0].Library); got != 4 {
		t.Errorf("library %d, want 4", got)
	}
}
