package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r10 g904: Whir of Invention cast with X=2 put Blasting Station
// (mana value 3) onto the battlefield; its search is limited to "an
// artifact card with mana value X or less". Rows are verbatim prod
// ast_dataset.jsonl entries.
const whirOfInventionRows = `
{"name": "Green Sun's Zenith", "oracle_text": "Search your library for a green creature card with mana value X or less, put it onto the battlefield, then shuffle. Shuffle Green Sun's Zenith into its owner's library.", "type_line": "Sorcery", "mana_cost": "{X}{G}", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Green Sun's Zenith", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "green", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "battlefield", "count": 1, "optional": false, "shuffle_after": true, "reveal": false, "rest": null}], "layer": null}, "raw": "search your library for a green creature card with mana value x or less, put it onto the battlefield, then shuffle"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Shuffle", "kind": "shuffle", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "shuffle ~ into its owner's library"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Whir of Invention", "oracle_text": "Improvise (Your artifacts can help cast this spell. Each artifact you tap after you're done activating mana abilities pays for {1}.)\nSearch your library for an artifact card with mana value X or less, put it onto the battlefield, then shuffle.", "type_line": "Instant", "mana_cost": "{X}{U}{U}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Whir of Invention", "abilities": [{"__ast_type__": "Keyword", "name": "improvise", "args": [], "raw": "improvise"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "battlefield", "count": 1, "optional": false, "shuffle_after": true, "reveal": false, "rest": null}], "layer": null}, "raw": "search your library for an artifact card with mana value x or less, put it onto the battlefield, then shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func tutorMVXResolve(t *testing.T, name string, x int, lib []*Card) *GameState {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(whirOfInventionRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get(name)
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active = 5, 2
	gs.Phase, gs.Step = "main", "precombat_main"
	gs.Seats[2].Library = lib
	card := &Card{Name: name, Owner: 2, Types: []string{"instant"}, CMC: 3, AST: ast}
	gs.Stack = append(gs.Stack, &StackItem{ID: 1, Controller: 2, Card: card, ChosenX: x, Effect: collectSpellEffect(card)})
	ResolveStackTop(gs)
	return gs
}

func mvxOnBattlefield(gs *GameState, seat int, name string) bool {
	for _, p := range gs.Seats[seat].Battlefield {
		if p.Card != nil && p.Card.Name == name {
			return true
		}
	}
	return false
}

func TestWhirOfInvention_RespectsManaValueX(t *testing.T) {
	lib := []*Card{
		{Name: "Blasting Station", Owner: 2, Types: []string{"artifact"}, CMC: 3, ManaCostString: "{3}"},
		{Name: "Mind Stone", Owner: 2, Types: []string{"artifact"}, CMC: 2, ManaCostString: "{2}"},
		{Name: "Island", Owner: 2, Types: []string{"basic", "land", "island"}},
	}
	gs := tutorMVXResolve(t, "Whir of Invention", 2, lib)
	if mvxOnBattlefield(gs, 2, "Blasting Station") {
		t.Fatal("Whir of Invention with X=2 fetched a mana value 3 artifact")
	}
	if !mvxOnBattlefield(gs, 2, "Mind Stone") {
		t.Fatal("Whir of Invention with X=2 didn't fetch the mana value 2 artifact")
	}
}

func TestGreenSunsZenith_RespectsManaValueX(t *testing.T) {
	lib := []*Card{
		{Name: "Craterhoof Behemoth", Owner: 2, Types: []string{"creature", "beast"}, Colors: []string{"G"}, CMC: 8, ManaCostString: "{5}{G}{G}{G}"},
		{Name: "Llanowar Elves", Owner: 2, Types: []string{"creature", "elf"}, Colors: []string{"G"}, CMC: 1, ManaCostString: "{G}"},
	}
	gs := tutorMVXResolve(t, "Green Sun's Zenith", 1, lib)
	if mvxOnBattlefield(gs, 2, "Craterhoof Behemoth") {
		t.Fatal("Green Sun's Zenith with X=1 fetched an 8-drop")
	}
	if !mvxOnBattlefield(gs, 2, "Llanowar Elves") {
		t.Fatal("Green Sun's Zenith with X=1 didn't fetch Llanowar Elves")
	}
}
