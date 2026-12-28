package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// A scry or surveil in a card's text really looks at the library and
// moves the cards the player chooses (CR 701.22a, 701.25a). The resolver
// used to only log the event, so Opt never bottomed anything and Notion
// Rain's surveil never filled the graveyard. Real rows, CastSpell, four
// seats; the hats send every looked-at card away.

type scryAwayHat struct{ GreedyHatStub }

func (*scryAwayHat) ChooseScry(gs *GameState, seatIdx int, cards []*Card) ([]*Card, []*Card) {
	return nil, cards
}
func (*scryAwayHat) ChooseSurveil(gs *GameState, seatIdx int, cards []*Card) ([]*Card, []*Card) {
	return cards, nil
}

func scryGame(t *testing.T, spell, color string, cmc int) (*GameState, *Card) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(scrySurveilRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(spell)
	if !ok {
		t.Fatalf("no row for %s", spell)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(5)), nil)
	gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 7, "main", "precombat_main"
	for i := 0; i < 4; i++ {
		gs.Seats[i].Life = 40
		gs.Seats[i].Hat = &scryAwayHat{}
		for _, n := range []string{"Top", "Second", "Third", "Fourth", "Fifth"} {
			gs.Seats[i].Library = append(gs.Seats[i].Library, &Card{Name: n, Owner: i, Types: []string{"land"}})
		}
	}
	types := []string{"instant"}
	if spell == "Notion Rain" {
		types = []string{"sorcery"}
	}
	c := &Card{Name: spell, AST: ast, Owner: 0, Types: types, CMC: cmc}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, c)
	AddMana(gs, gs.Seats[0], color, cmc, "probe")
	return gs, c
}

func scryNames(cards []*Card) []string {
	var out []string
	for _, c := range cards {
		out = append(out, c.DisplayName())
	}
	return out
}

func TestScryFromCardText_Opt(t *testing.T) {
	gs, opt := scryGame(t, "Opt", "U", 1)
	opt.ManaCostString = "{U}"
	if err := CastSpell(gs, 0, opt, nil); err != nil {
		t.Fatal(err)
	}
	// Scry 1 sends "Top" to the bottom, then Opt draws "Second".
	got := strings.Join(scryNames(gs.Seats[0].Library), ",")
	if got != "Third,Fourth,Fifth,Top" {
		t.Errorf("library after Opt = %s, want Third,Fourth,Fifth,Top", got)
	}
	if h := strings.Join(scryNames(gs.Seats[0].Hand), ","); h != "Second" {
		t.Errorf("hand after Opt = %s, want Second", h)
	}
}

func TestSurveilFromCardText_NotionRain(t *testing.T) {
	gs, rain := scryGame(t, "Notion Rain", "U", 3)
	rain.ManaCostString = "{1}{U}{B}"
	gs.Seats[0].Mana.U, gs.Seats[0].Mana.B = 2, 1
	if err := CastSpell(gs, 0, rain, nil); err != nil {
		t.Fatal(err)
	}
	// Surveil 2 bins "Top" and "Second", then it draws "Third" and "Fourth".
	gy := strings.Join(scryNames(gs.Seats[0].Graveyard), ",")
	if !strings.Contains(gy, "Top") || !strings.Contains(gy, "Second") {
		t.Errorf("graveyard after Notion Rain = %s, want Top and Second surveilled into it", gy)
	}
	if h := strings.Join(scryNames(gs.Seats[0].Hand), ","); h != "Third,Fourth" {
		t.Errorf("hand after Notion Rain = %s, want Third,Fourth", h)
	}
}

const scrySurveilRows = `{"name": "Opt", "oracle_text": "Scry 1. (Look at the top card of your library. You may put that card on the bottom.)\nDraw a card.", "type_line": "Instant", "mana_cost": "{U}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Opt", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Scry", "kind": "scry", "count": 1}], "layer": null}, "raw": "scry 1"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Sinister Sabotage", "oracle_text": "Counter target spell.\nSurveil 1. (Look at the top card of your library. You may put it into your graveyard.)", "type_line": "Instant", "mana_cost": "{1}{U}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Sinister Sabotage", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterSpell", "kind": "counter_spell", "target": {"__ast_type__": "Filter", "base": "spell", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "unless": null}], "layer": null}, "raw": "counter target spell"}, {"__ast_type__": "Keyword", "name": "surveil", "args": ["1"], "raw": "surveil 1"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Notion Rain", "oracle_text": "Surveil 2, then draw two cards. Notion Rain deals 2 damage to you. (To surveil 2, look at the top two cards of your library, then put any number of them into your graveyard and the rest on top of your library in any order.)", "type_line": "Sorcery", "mana_cost": "{1}{U}{B}", "cmc": 3.0, "colors": ["B", "U"], "ast": {"__ast_type__": "CardAST", "name": "Notion Rain", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Surveil", "kind": "surveil", "count": 2}, {"__ast_type__": "Draw", "kind": "draw", "count": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}], "layer": null}, "raw": "surveil 2, then draw two cards"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_damage", "args": [2], "layer": null}, "raw": "~ deals 2 damage to you"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
