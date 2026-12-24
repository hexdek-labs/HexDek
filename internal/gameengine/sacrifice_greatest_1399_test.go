package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1399 — Flare of Malice: "Each opponent sacrifices a creature or
// planeswalker with the greatest mana value among creatures and
// planeswalkers they control." The export keeps only "sacrifices a
// creature", so the opponent sacrificed its smallest creature (tape r3
// g204 #888-#889: a 2/2 token over two four-drops). Row is the verbatim
// prod ast_dataset.jsonl entry.
const flareOfMaliceRow = `
{"name": "Flare of Malice", "oracle_text": "You may sacrifice a nontoken black creature rather than pay this spell's mana cost.\nEach opponent sacrifices a creature or planeswalker with the greatest mana value among creatures and planeswalkers they control.", "type_line": "Instant", "mana_cost": "{2}{B}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Flare of Malice", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "alt_cost_sacrifice", "args": ["nontoken black creature"], "layer": null}], "layer": null}, "raw": "you may sacrifice a nontoken black creature rather than pay this spell's mana cost"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "each_opponent"}], "layer": null}, "raw": "each opponent sacrifices a creature or planeswalker with the greatest mana value among creatures and planeswalkers they control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestSacrificeGreatest_FlareOfMaliceTakesTheBiggest(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(flareOfMaliceRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Flare of Malice")
	gs := NewGameState(2, rand.New(rand.NewSource(3)), nil)
	gs.Cards = corpus
	gs.Active, gs.Turn = 0, 3
	gs.Phase, gs.Step = "main", "precombat_main"
	small := &Permanent{Card: &Card{Name: "Grizzly Bears", Owner: 1, Types: []string{"creature", "bear"}, BasePower: 2, BaseToughness: 2, CMC: 2},
		Controller: 1, Owner: 1, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	big := &Permanent{Card: &Card{Name: "Gelatinous Cube", Owner: 1, Types: []string{"creature", "ooze"}, BasePower: 4, BaseToughness: 3, CMC: 4},
		Controller: 1, Owner: 1, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, small, big)
	flare := &Card{Name: "Flare of Malice", AST: ast, Owner: 0, Types: []string{"instant"}, CMC: 4}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, flare)
	for _, c := range []string{"B", "B", "C", "C"} {
		AddMana(gs, gs.Seats[0], c, 1, "test")
	}
	if err := CastSpell(gs, 0, flare, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if len(gs.Seats[1].Battlefield) != 1 || gs.Seats[1].Battlefield[0] != small {
		names := []string{}
		for _, p := range gs.Seats[1].Battlefield {
			names = append(names, p.Card.DisplayName())
		}
		t.Fatalf("opponent kept %v, want only Grizzly Bears (the mana value 4 Gelatinous Cube is sacrificed)", names)
	}
}
