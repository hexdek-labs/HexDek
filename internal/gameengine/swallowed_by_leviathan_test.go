package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r13 g1203 #1237: Swallowed by Leviathan ("Choose target spell.
// Surveil 2, then counter the chosen spell unless its controller pays {1}
// for each card in your graveyard") was cast with an empty stack and
// resolved to nothing; its body is a long-tail custom slug. Verbatim prod
// row.
const swallowedByLeviathanRow = `{"name": "Swallowed by Leviathan", "oracle_text": "Choose target spell. Surveil 2, then counter the chosen spell unless its controller pays {1} for each card in your graveyard. (To surveil 2, look at the top two cards of your library, then put any number of them into your graveyard and the rest on top of your library in any order.)", "type_line": "Instant", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Swallowed by Leviathan", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["swallowed_by_leviathan"], "layer": null}, "raw": "<long-tail:swallowed_by_leviathan>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func leviathanCard(t *testing.T) *Card {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(swallowedByLeviathanRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Swallowed by Leviathan")
	if !ok {
		t.Fatal("no Swallowed by Leviathan row")
	}
	return &Card{Name: "Swallowed by Leviathan", Owner: 0, Types: []string{"instant"}, AST: ast, CMC: 2, ManaCostString: "{1}{U}"}
}

func leviathanSeat0(t *testing.T, gs *GameState) *Card {
	c := leviathanCard(t)
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, c)
	for i := 0; i < 4; i++ {
		gs.Seats[0].Library = append(gs.Seats[0].Library, &Card{Name: "Lib", Owner: 0, Types: []string{"instant"}})
	}
	AddMana(gs, gs.Seats[0], "U", 1, "test")
	AddMana(gs, gs.Seats[0], "C", 1, "test")
	return c
}

func TestSwallowedByLeviathan_NoSpellNoCast(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 30, 0, "beginning", "draw"
	c := leviathanSeat0(t, gs)
	if err := CastSpell(gs, 0, c, nil); err == nil {
		t.Fatal("Swallowed by Leviathan was cast with no spell on the stack")
	}
}

func TestSwallowedByLeviathan_CountersWhenTaxUnpaid(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 30, 2, "main", "precombat_main"
	for i := 0; i < 3; i++ {
		gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, &Card{Name: "Old", Owner: 0, Types: []string{"sorcery"}})
	}
	target := &StackItem{Controller: 2, Kind: "spell", Card: &Card{Name: "Opposing Spell", Owner: 2, Types: []string{"sorcery"}, CMC: 5}}
	gs.Stack = append(gs.Stack, target)
	c := leviathanSeat0(t, gs)
	if err := CastSpell(gs, 0, c, nil); err != nil {
		t.Fatal(err)
	}
	ResolveStackTop(gs)
	if !target.Countered {
		t.Fatal("the targeted spell was not countered; its controller had no mana for the graveyard tax")
	}
}

func TestSwallowedByLeviathan_ControllerPaysTax(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 30, 2, "main", "precombat_main"
	target := &StackItem{Controller: 2, Kind: "spell", Card: &Card{Name: "Opposing Spell", Owner: 2, Types: []string{"sorcery"}, CMC: 5}}
	gs.Stack = append(gs.Stack, target)
	AddMana(gs, gs.Seats[2], "C", 10, "test")
	c := leviathanSeat0(t, gs)
	if err := CastSpell(gs, 0, c, nil); err != nil {
		t.Fatal(err)
	}
	ResolveStackTop(gs)
	if target.Countered {
		t.Fatal("the spell was countered although its controller could pay {1} per card in the caster's graveyard")
	}
}
