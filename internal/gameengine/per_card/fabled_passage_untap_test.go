package per_card

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Fabled Passage: "... put it onto the battlefield tapped, then shuffle.
// Then if you control four or more lands, untap that land." The shared
// fetchland handler always put it in untapped. Rows are verbatim; four
// seats; registry loaded.
const passageRows = `{"name": "Fabled Passage", "oracle_text": "{T}, Sacrifice this land: Search your library for a basic land card, put it onto the battlefield tapped, then shuffle. Then if you control four or more lands, untap that land.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Fabled Passage", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "basic_land_card", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "battlefield", "count": 1, "optional": false, "shuffle_after": true, "reveal": false, "rest": null}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["you control four or more lands"]}, "body": {"__ast_type__": "UntapEffect", "kind": "untap", "target": {"__ast_type__": "Filter", "base": "that_thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}]}, "timing_restriction": null, "raw": "{t}, sacrifice this land: search your library for a basic land card, put it onto the battlefield tapped, then shuffle. then if you control four or more lands, untap that land"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Evolving Wilds", "oracle_text": "{T}, Sacrifice this land: Search your library for a basic land card, put it onto the battlefield tapped, then shuffle.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Evolving Wilds", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "basic_land_card", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "battlefield", "count": 1, "optional": false, "shuffle_after": true, "reveal": false, "rest": null}, "timing_restriction": null, "raw": "{t}, sacrifice this land: search your library for a basic land card, put it onto the battlefield tapped, then shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func passageCrack(t *testing.T, fetch string, otherLands int) *gameengine.Permanent {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(passageRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(fetch)
	if !ok {
		t.Fatalf("fixture missing %q", fetch)
	}
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(808)), nil)
	gs.Active, gs.Phase, gs.Step = 1, "main", "precombat_main"
	for i := 0; i < otherLands; i++ {
		gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, &gameengine.Permanent{
			Card: &gameengine.Card{Name: "Wastes", Owner: 1, Types: []string{"basic", "land"}}, Controller: 1, Owner: 1,
			Flags: map[string]int{}, Counters: map[string]int{}})
	}
	island := &gameengine.Card{Name: "Island", Owner: 1, Types: []string{"basic", "land", "island"}, TypeLine: "basic land — island"}
	gs.Seats[1].Library = append(gs.Seats[1].Library, &gameengine.Card{Name: "Craw Wurm", Owner: 1, Types: []string{"creature"}}, island)
	p := &gameengine.Permanent{Card: &gameengine.Card{Name: fetch, Owner: 1, AST: ast, Types: []string{"land"}}, Controller: 1, Owner: 1,
		Flags: map[string]int{}, Counters: map[string]int{}}
	gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, p)
	if err := gameengine.ActivateAbility(gs, 1, p, 0, nil); err != nil {
		t.Fatalf("crack %s: %v", fetch, err)
	}
	gameengine.DrainStack(gs)
	for _, q := range gs.Seats[1].Battlefield {
		if q.Card == island {
			return q
		}
	}
	t.Fatalf("%s found no Island", fetch)
	return nil
}

func TestFabledPassage_TappedUnlessFourLands(t *testing.T) {
	if p := passageCrack(t, "Fabled Passage", 2); !p.Tapped {
		t.Fatal("three lands after the fetch: the Island stays tapped")
	}
	if p := passageCrack(t, "Fabled Passage", 3); p.Tapped {
		t.Fatal("four lands after the fetch: the Island is untapped")
	}
}

// Sibling (not on the benchmark): Evolving Wilds has no untap clause.
func TestFabledPassage_EvolvingWildsStaysTapped(t *testing.T) {
	if p := passageCrack(t, "Evolving Wilds", 5); !p.Tapped {
		t.Fatal("Evolving Wilds' land enters tapped whatever you control")
	}
}
