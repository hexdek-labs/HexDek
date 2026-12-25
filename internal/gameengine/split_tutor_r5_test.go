package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r5 g406: Flare of Cultivation's "Search your library for up to two
// basic land cards, reveal those cards, put one onto the battlefield tapped
// and the other into your hand" put one land onto the battlefield untapped
// and nothing into the hand. The exporter wrote count 1 / destination
// battlefield. Verbatim prod AST row.
const flareRow = `{"name": "Flare of Cultivation", "oracle_text": "You may sacrifice a nontoken green creature rather than pay this spell's mana cost.\nSearch your library for up to two basic land cards, reveal those cards, put one onto the battlefield tapped and the other into your hand, then shuffle.", "type_line": "Sorcery", "mana_cost": "{1}{G}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Flare of Cultivation", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "alt_cost_sacrifice", "args": ["nontoken green creature"], "layer": null}], "layer": null}, "raw": "you may sacrifice a nontoken green creature rather than pay this spell's mana cost"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "basic_land_card", "quantifier": "up_to_n", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "battlefield", "count": 1, "optional": false, "shuffle_after": true, "reveal": false, "rest": null}], "layer": null}, "raw": "search your library for up to two basic land cards, reveal those cards, put one onto the battlefield tapped and the other into your hand, then shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestSplitTutor_FlareOfCultivation(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(flareRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get("Flare of Cultivation")
	if !ok {
		t.Fatal("no row")
	}
	gs := NewGameState(2, rand.New(rand.NewSource(21)), nil)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	s := gs.Seats[0]
	s.Library = append(s.Library,
		&Card{Name: "Grizzly Bears", Owner: 0, Types: []string{"creature"}},
		&Card{Name: "Forest", Owner: 0, Types: []string{"basic", "land", "forest"}, TypeLine: "Basic Land — Forest"},
		&Card{Name: "Island", Owner: 0, Types: []string{"basic", "land", "island"}, TypeLine: "Basic Land — Island"},
		&Card{Name: "Swamp", Owner: 0, Types: []string{"basic", "land", "swamp"}, TypeLine: "Basic Land — Swamp"},
	)
	card := &Card{Name: "Flare of Cultivation", Owner: 0, Types: []string{"sorcery"}, AST: ast}
	gs.Stack = append(gs.Stack, &StackItem{ID: 1, Controller: 0, Card: card, Effect: collectSpellEffect(card)})
	ResolveStackTop(gs)
	lands, untapped := 0, 0
	for _, p := range s.Battlefield {
		if p.IsLand() {
			lands++
			if !p.Tapped {
				untapped++
			}
		}
	}
	if lands != 1 || untapped != 0 {
		t.Fatalf("%d lands entered (%d untapped), want exactly one, tapped", lands, untapped)
	}
	inHand := 0
	for _, h := range s.Hand {
		if cardHasType(h, "land") {
			inHand++
		}
	}
	if inHand != 1 {
		t.Fatalf("%d basic lands went to hand, want 1", inHand)
	}
}
