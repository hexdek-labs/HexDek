package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r15 #996: Evolving Wilds ("Search your library for a basic land
// card") fetched Breeding Pool, a nonbasic Forest Island. Verbatim prod row.
const evolvingWildsRow = `{"name": "Evolving Wilds", "oracle_text": "{T}, Sacrifice this land: Search your library for a basic land card, put it onto the battlefield tapped, then shuffle.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Evolving Wilds", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "basic_land_card", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "battlefield", "count": 1, "optional": false, "shuffle_after": true, "reveal": false, "rest": null}, "timing_restriction": null, "raw": "{t}, sacrifice this land: search your library for a basic land card, put it onto the battlefield tapped, then shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestEvolvingWildsR15_FetchesOnlyABasicLand(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(evolvingWildsRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Evolving Wilds")
	gs := newGame(t, 4)
	gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 35, "main", "precombat_main"
	wilds := addPerm(gs, 0, "Evolving Wilds", "land")
	wilds.Card.AST = ast
	pool := &gameengine.Card{Name: "Breeding Pool", Owner: 0, Types: []string{"land", "forest", "island"}, TypeLine: "land \u2014 forest island"}
	forest := &gameengine.Card{Name: "Forest", Owner: 0, Types: []string{"basic", "land", "forest"}, TypeLine: "basic land \u2014 forest"}
	gs.Seats[0].Library = append(gs.Seats[0].Library, pool, forest)
	if err := gameengine.ActivateAbility(gs, 0, wilds, 0, nil); err != nil {
		t.Fatalf("activate: %v", err)
	}
	gameengine.DrainStack(gs)
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == pool {
			t.Fatal("Evolving Wilds fetched Breeding Pool, a nonbasic land")
		}
	}
	found := false
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == forest {
			found = true
		}
	}
	if !found {
		t.Fatal("Evolving Wilds did not fetch the basic Forest")
	}
}
