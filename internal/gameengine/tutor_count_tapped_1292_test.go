package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// #1292 — "search your library for up to two basic land cards, put them
// onto the battlefield tapped" was exported with count 1 and destination
// "battlefield": Migration Path fetched one land, untapped. Rows are
// verbatim prod ast_dataset.jsonl entries (2026-12-23 export).
const tutorCountRows = `
{"name": "Thunderherd Migration", "oracle_text": "As an additional cost to cast this spell, reveal a Dinosaur card from your hand or pay {1}.\nSearch your library for a basic land card, put it onto the battlefield tapped, then shuffle.", "type_line": "Sorcery", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Thunderherd Migration", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "additional_cost", "args": ["as an additional cost to cast this spell, reveal a dinosaur card from your hand or pay {1}"], "layer": null}, "raw": "as an additional cost to cast this spell, reveal a dinosaur card from your hand or pay {1}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "basic_land_card", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "battlefield", "count": 1, "optional": false, "shuffle_after": true, "reveal": false, "rest": null}], "layer": null}, "raw": "search your library for a basic land card, put it onto the battlefield tapped, then shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Migration Path", "oracle_text": "Search your library for up to two basic land cards, put them onto the battlefield tapped, then shuffle.\nCycling {2} ({2}, Discard this card: Draw a card.)", "type_line": "Sorcery", "mana_cost": "{3}{G}", "cmc": 4.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Migration Path", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "basic_land_card", "quantifier": "up_to_n", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "battlefield", "count": 1, "optional": false, "shuffle_after": true, "reveal": false, "rest": null}], "layer": null}, "raw": "search your library for up to two basic land cards, put them onto the battlefield tapped, then shuffle"}, {"__ast_type__": "Keyword", "name": "cycling", "args": ["{2}"], "raw": "cycling {2}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func tutorCountAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(tutorCountRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return ast
}

func tutorBasics(gs *GameState) {
	gs.Seats[0].Library = nil
	for _, n := range []string{"Forest", "Island", "Plains"} {
		gs.Seats[0].Library = append(gs.Seats[0].Library, &Card{Name: n, Owner: 0,
			Types: []string{"basic", "land", strings.ToLower(n)}, TypeLine: "Basic Land — " + n})
	}
	gs.Seats[0].Library = append(gs.Seats[0].Library, &Card{Name: "Bear", Owner: 0, Types: []string{"creature"}})
}

func landsOnBattlefield(gs *GameState) (n, tapped int) {
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsLand() {
			n++
			if p.Tapped {
				tapped++
			}
		}
	}
	return
}

func TestTutorCount_MigrationPathFetchesTwoTapped(t *testing.T) {
	gs := sbGame(t)
	tutorBasics(gs)
	card := &Card{Name: "Migration Path", Owner: 0, Types: []string{"sorcery"}, ManaCostString: "{3}{G}", CMC: 4,
		AST: tutorCountAST(t, "Migration Path")}
	sbCast(t, gs, card, 4)
	if n, tapped := landsOnBattlefield(gs); n != 2 || tapped != 2 {
		t.Errorf("lands %d (tapped %d), want 2 tapped", n, tapped)
	}
}

func TestTutorCount_ThunderherdMigrationLandEntersTapped(t *testing.T) {
	gs := sbGame(t)
	tutorBasics(gs)
	card := &Card{Name: "Thunderherd Migration", Owner: 0, Types: []string{"sorcery"}, ManaCostString: "{1}{G}", CMC: 2,
		AST: tutorCountAST(t, "Thunderherd Migration")}
	sbCast(t, gs, card, 2)
	if n, tapped := landsOnBattlefield(gs); n != 1 || tapped != 1 {
		t.Errorf("lands %d (tapped %d), want 1 tapped", n, tapped)
	}
}
