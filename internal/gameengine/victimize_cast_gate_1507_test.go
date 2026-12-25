package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1507 / tape r6 g504: Victimize ("Choose two target creature cards in
// your graveyard. Sacrifice a creature. ...") was cast with one creature
// card, or none, in its caster's graveyard. Row as exported by
// scripts/export_ast_dataset.py.
const victimizeRow = `{"name": "Victimize", "oracle_text": "Choose two target creature cards in your graveyard. Sacrifice a creature. If you do, return the chosen cards to the battlefield tapped.", "type_line": "Sorcery", "ast": {"__ast_type__": "CardAST", "name": "Victimize", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "choose-n-gy-creatures", "args": [], "layer": null}, "raw": "choose two target creature cards in your graveyard"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "creature. if you do, return the chosen cards to the battlefield tapped", "quantifier": "one", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "controller"}], "layer": null}, "raw": "sacrifice a creature. if you do, return the chosen cards to the battlefield tapped"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func victimizeCard(t *testing.T) *Card {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(victimizeRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Victimize")
	if !ok {
		t.Fatal("row not loaded")
	}
	return &Card{Name: "Victimize", Owner: 0, Types: []string{"sorcery"},
		CMC: 3, Colors: []string{"B"}, ManaCostString: "{2}{B}", AST: ast}
}

func victimizeGame(t *testing.T, gyCreatures int) (*GameState, *Card) {
	t.Helper()
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	addBattlefield(gs, 0, "Fodder", 1, 1, "creature")
	for i := 0; i < gyCreatures; i++ {
		gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard,
			&Card{Name: "Dead Bear", Owner: 0, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2})
	}
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, &Card{Name: "Dead Land", Owner: 0, Types: []string{"land"}})
	v := victimizeCard(t)
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, v)
	AddMana(gs, gs.Seats[0], "B", 3, "probe")
	return gs, v
}

func TestVictimize_NeedsTwoCreatureCards(t *testing.T) {
	for _, n := range []int{0, 1} {
		gs, v := victimizeGame(t, n)
		if err := CastSpell(gs, 0, v, nil); err == nil {
			t.Fatalf("Victimize was cast with %d creature card(s) in the graveyard", n)
		}
	}
}

func TestVictimize_CastableWithTwo(t *testing.T) {
	gs, v := victimizeGame(t, 2)
	if err := CastSpell(gs, 0, v, nil); err != nil {
		t.Fatalf("Victimize not castable with two creature cards: %v", err)
	}
}
