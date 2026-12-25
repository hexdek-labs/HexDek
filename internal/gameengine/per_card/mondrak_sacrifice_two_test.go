package per_card

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1399: Mondrak's "{1}{W/P}{W/P}, Sacrifice two other artifacts and/or
// creatures: Put an indestructible counter on Mondrak." The engine read
// "artifacts and/or creatures" as unparseable and sacrificed one, then the
// handler paid the mana again, sacrificed two more and added a counter on
// top of the parsed effect's. Row is the verbatim prod ast_dataset.jsonl
// entry.
const mondrakRow = `
{"name": "Mondrak, Glory Dominus", "oracle_text": "If one or more tokens would be created under your control, twice that many of those tokens are created instead.\n{1}{W/P}{W/P}, Sacrifice two other artifacts and/or creatures: Put an indestructible counter on Mondrak. ({W/P} can be paid with either {W} or 2 life.)", "type_line": "Legendary Creature — Phyrexian Horror", "mana_cost": "{2}{W}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Mondrak, Glory Dominus", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "replacement_static", "args": ["if one or more tokens would be created"], "layer": null}, "raw": "if one or more tokens would be created under your control, twice that many of those tokens are created instead"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{w/p}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": true, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{w/p}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": true, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "other", "quantifier": "one", "count": 2, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "indestructible", "target": {"__ast_type__": "Filter", "base": "thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{1}{w/p}{w/p}, sacrifice two other artifacts and/or creatures: put an indestructible counter on ~"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestMondrak_RealActivationSacrificesTwoForOneCounter(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(mondrakRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Mondrak, Glory Dominus")
	gs := gameengine.NewGameState(2, rand.New(rand.NewSource(7)), nil)
	gs.Cards = corpus
	gs.Active, gs.Turn = 0, 3
	gs.Phase, gs.Step = "main", "precombat_main"
	m := &gameengine.Permanent{Card: &gameengine.Card{Name: "Mondrak, Glory Dominus", AST: ast, Owner: 0, Types: []string{"legendary", "creature", "phyrexian", "horror"}, BasePower: 4, BaseToughness: 4},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, m)
	for _, n := range []string{"Sol Ring", "Mind Stone", "Arcane Signet"} {
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, &gameengine.Permanent{
			Card:       &gameengine.Card{Name: n, Owner: 0, Types: []string{"artifact"}},
			Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}})
	}
	for _, c := range []string{"W", "C"} {
		gameengine.AddMana(gs, gs.Seats[0], c, 4, "test")
	}
	if err := gameengine.ActivateAbility(gs, 0, m, 1, nil); err != nil {
		t.Fatalf("activate: %v", err)
	}
	gameengine.DrainStack(gs)
	if got := len(gs.Seats[0].Graveyard); got != 2 {
		t.Errorf("%d permanents sacrificed, want 2", got)
	}
	if got := m.Counters["indestructible"]; got != 1 {
		t.Errorf("%d indestructible counters, want 1", got)
	}
}
