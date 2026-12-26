package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Look/reveal the top four, take one (or the lands), the rest into the
// graveyard: Forbidden Alchemy (LookAt + a Tutor whose "rest" field was
// never read), Mulch (Reveal + an unmatched residual) and Satyr Wayfinder
// (Reveal + an unrun fetch_land_tail + Mill "rest"). Verbatim prod rows.
const revealLandsRows = `{"name": "Mulch", "oracle_text": "Reveal the top four cards of your library. Put all land cards revealed this way into your hand and the rest into your graveyard.", "type_line": "Sorcery", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Mulch", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Reveal", "kind": "reveal", "source": "top_of_library", "count": 4, "actor": "controller"}], "layer": null}, "raw": "reveal the top four cards of your library"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["put all land cards revealed this way into your hand and the rest into your graveyard"], "layer": null}], "layer": null}, "raw": "put all land cards revealed this way into your hand and the rest into your graveyard"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Forbidden Alchemy", "oracle_text": "Look at the top four cards of your library. Put one of them into your hand and the rest into your graveyard.\nFlashback {6}{B} (You may cast this card from your graveyard for its flashback cost. Then exile it.)", "type_line": "Instant", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Forbidden Alchemy", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "LookAt", "kind": "look_at", "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "zone": "library_top_n", "count": 1}], "layer": null}, "raw": "look at the top four cards of your library"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "card_from_revealed", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "hand", "count": 1, "optional": false, "shuffle_after": false, "reveal": true, "rest": "graveyard"}], "layer": null}, "raw": "put one of them into your hand and the rest into your graveyard"}, {"__ast_type__": "Keyword", "name": "flashback", "args": ["{6}{b}"], "raw": "flashback {6}{b}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Satyr Wayfinder", "oracle_text": "When this creature enters, reveal the top four cards of your library. You may put a land card from among them into your hand. Put the rest into your graveyard.", "type_line": "Creature — Satyr", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Satyr Wayfinder", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Reveal", "kind": "reveal", "source": "top_of_library", "count": 4, "actor": "controller"}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, reveal the top four cards of your library"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "fetch_land_tail", "args": [], "layer": null}, "raw": "you may put a land card from among them into your hand"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Mill", "kind": "mill", "count": "rest", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "put the rest into your graveyard"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func revealLandsAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(revealLandsRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	return ast
}

// revealLandsLibrary: top four are Opt, Forest, Shock, Island; then two more.
func revealLandsLibrary(gs *GameState, seat int) {
	gs.Seats[seat].Library = []*Card{
		{Name: "Opt", Owner: seat, Types: []string{"instant"}, CMC: 1},
		{Name: "Forest", Owner: seat, Types: []string{"basic", "land", "forest"}},
		{Name: "Shock", Owner: seat, Types: []string{"instant"}, CMC: 1},
		{Name: "Island", Owner: seat, Types: []string{"basic", "land", "island"}},
		{Name: "Fifth", Owner: seat, Types: []string{"sorcery"}, CMC: 2},
		{Name: "Sixth", Owner: seat, Types: []string{"sorcery"}, CMC: 2},
	}
}

func castRevealLands(t *testing.T, name string, cost []string) *GameState {
	t.Helper()
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 6, 0, "main", "precombat_main"
	revealLandsLibrary(gs, 0)
	card := &Card{Name: name, Owner: 0, Types: []string{"instant"}, AST: revealLandsAST(t, name), CMC: len(cost)}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	for _, c := range cost {
		AddMana(gs, gs.Seats[0], c, 1, "test")
	}
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	return gs
}

func revealHandNames(gs *GameState, seat int) []string {
	var out []string
	for _, c := range gs.Seats[seat].Hand {
		out = append(out, c.Name)
	}
	return out
}


func TestRevealLandsRest_Mulch(t *testing.T) {
	gs := castRevealLands(t, "Mulch", []string{"G", "C"})
	names := strings.Join(revealHandNames(gs, 0), ",")
	if names != "Forest,Island" {
		t.Fatalf("hand %q, want the two revealed lands", names)
	}
	if got := len(gs.Seats[0].Graveyard); got != 3 {
		t.Fatalf("graveyard %d, want 3 (Opt, Shock and Mulch)", got)
	}
	if got := len(gs.Seats[0].Library); got != 2 {
		t.Fatalf("library %d, want 2", got)
	}
}

func TestRevealLandsRest_SatyrWayfinder(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 6, 0, "main", "precombat_main"
	revealLandsLibrary(gs, 0)
	satyr := addBattlefield(gs, 0, "Satyr Wayfinder", 1, 1, "creature", "satyr")
	satyr.Card.AST = revealLandsAST(t, "Satyr Wayfinder")
	FirePermanentETBTriggers(gs, satyr)
	DrainStack(gs)
	if len(gs.Seats[0].Hand) != 1 || !cardHasType(gs.Seats[0].Hand[0], "land") {
		t.Fatalf("hand %v, want one land from the top four", revealHandNames(gs, 0))
	}
	if got := len(gs.Seats[0].Graveyard); got != 3 {
		t.Fatalf("graveyard %d, want 3 (the rest of the top four)", got)
	}
}
