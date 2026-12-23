package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// library_tuck had no resolve case. Rows are verbatim prod
// ast_dataset.jsonl entries (export 2026-10-16), activated through the
// real ActivateAbility path.
const libraryTuckRows = `
{"name": "Tomb Trawler", "oracle_text": "{2}: Put target card from your graveyard on the bottom of your library.", "type_line": "Artifact Creature — Golem", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Tomb Trawler", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "library_tuck", "args": ["graveyard"], "layer": null}, "timing_restriction": null, "raw": "{2}: put target card from your graveyard on the bottom of your library"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Chrome Companion", "oracle_text": "Whenever this creature becomes tapped, you gain 1 life.\n{2}, {T}: Put target card from a graveyard on the bottom of its owner's library.", "type_line": "Artifact Creature — Dog", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Chrome Companion", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "becomes_tapped", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature becomes tapped, you gain 1 life"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "library_tuck", "args": ["graveyard"], "layer": null}, "timing_restriction": null, "raw": "{2}, {t}: put target card from a graveyard on the bottom of its owner's library"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func activateTuck(t *testing.T, name string, setup func(gs *GameState)) (*GameState, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(libraryTuckRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get(name)
	gs := newFixtureGame(t)
	setup(gs)
	p := addBattlefieldWithAST(gs, 0, name, 2, 2, ast, "artifact", "creature")
	gs.Active = 0
	gs.Seats[0].ManaPool = 2
	idx := -1
	for i, ab := range ast.Abilities {
		if _, ok := ab.(*gameast.Activated); ok {
			idx = i
		}
	}
	if err := ActivateAbility(gs, 0, p, idx, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	return gs, p
}

func TestLibraryTuck_ChromeCompanionHatesOpponentsBestCard(t *testing.T) {
	big := &Card{Name: "Griselbrand", Owner: 1, Types: []string{"creature"}, CMC: 8}
	gs, p := activateTuck(t, "Chrome Companion", func(gs *GameState) {
		gs.Seats[1].Graveyard = []*Card{{Name: "Small", Owner: 1, CMC: 1}, big}
		gs.Seats[1].Library = []*Card{{Name: "Top", Owner: 1}}
	})
	lib := gs.Seats[1].Library
	if len(lib) != 2 || lib[len(lib)-1] != big {
		t.Errorf("Griselbrand should be on the BOTTOM of its owner's library, library = %v", lib)
	}
	if n := p.Flags["parser_gap"]; n != 0 {
		t.Errorf("parser_gap flag = %d, want 0", n)
	}
}

func TestLibraryTuck_TombTrawlerUsesOwnGraveyard(t *testing.T) {
	mine := &Card{Name: "My Bomb", Owner: 0, CMC: 6}
	gs, _ := activateTuck(t, "Tomb Trawler", func(gs *GameState) {
		gs.Seats[0].Graveyard = []*Card{mine}
		gs.Seats[1].Graveyard = []*Card{{Name: "Their Bomb", Owner: 1, CMC: 9}}
	})
	if len(gs.Seats[1].Graveyard) != 1 {
		t.Errorf("Tomb Trawler must not touch the opponent's graveyard")
	}
	lib := gs.Seats[0].Library
	if len(lib) == 0 || lib[len(lib)-1] != mine {
		t.Errorf("My Bomb should be at the bottom of my library")
	}
}
