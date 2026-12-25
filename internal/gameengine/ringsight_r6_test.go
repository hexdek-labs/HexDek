package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r6 g501: Ringsight ("Search your library for a card that shares a
// color with a legendary creature you control") found Fell the Profane
// while its caster controlled no legendary creature. The "shares a color"
// clause sat in the query's Extra, unread. Verbatim prod AST row.
const ringsightRow = `{"name": "Ringsight", "oracle_text": "The Ring tempts you. Search your library for a card that shares a color with a legendary creature you control, reveal it, put it into your hand, then shuffle.", "type_line": "Sorcery", "mana_cost": "{1}{U}{B}", "cmc": 3.0, "colors": ["B", "U"], "ast": {"__ast_type__": "CardAST", "name": "Ringsight", "abilities": [{"__ast_type__": "Keyword", "name": "the ring tempts you", "args": [], "raw": "the ring tempts you"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "card", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["a card that shares a color with a legendary creature you control, reveal it"]}, "destination": "hand", "count": 1, "optional": false, "shuffle_after": true, "reveal": false, "rest": null}], "layer": null}, "raw": "search your library for a card that shares a color with a legendary creature you control, reveal it, put it into your hand, then shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestRingsight_SharesAColorWithALegend(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(ringsightRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Ringsight")
	var tut *gameast.Tutor
	for _, ab := range ast.Abilities {
		if st, ok := ab.(*gameast.Static); ok && st.Modification != nil {
			for _, a := range st.Modification.Args {
				if x, ok := a.(*gameast.Tutor); ok {
					tut = x
				}
			}
		}
	}
	if tut == nil {
		t.Fatal("no tutor")
	}
	mk := func() *GameState {
		gs := NewGameState(2, nil, nil)
		gs.Seats[0].Library = []*Card{
			{Name: "Fell the Profane", Owner: 0, Types: []string{"sorcery"}, Colors: []string{"B"}},
			{Name: "Swords to Plowshares", Owner: 0, Types: []string{"instant"}, Colors: []string{"W"}},
		}
		return gs
	}
	gs := mk()
	ResolveTutorGeneric(gs, 0, tut)
	if len(gs.Seats[0].Hand) != 0 {
		t.Fatalf("with no legendary creature Ringsight found %s", gs.Seats[0].Hand[0].Name)
	}
	gs = mk()
	legend := addBattlefield(gs, 0, "Thalia", 2, 1, "creature", "legendary", "human")
	legend.Card.Colors = []string{"W"}
	ResolveTutorGeneric(gs, 0, tut)
	if len(gs.Seats[0].Hand) != 1 || gs.Seats[0].Hand[0].Name != "Swords to Plowshares" {
		t.Fatalf("with a white legend Ringsight found %v, want Swords to Plowshares", gs.Seats[0].Hand)
	}
}
