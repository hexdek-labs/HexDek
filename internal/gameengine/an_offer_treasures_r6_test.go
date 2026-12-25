package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r6 g501/g506: An Offer You Can't Refuse countered the spell but its
// controller got no Treasures ("Its controller creates two Treasure
// tokens" resolved as a residual doing nothing). Row as exported by
// scripts/export_ast_dataset.py.
const offerRow = `{"name": "An Offer You Can't Refuse", "oracle_text": "Counter target noncreature spell. Its controller creates two Treasure tokens. (They're artifacts with \"{T}, Sacrifice this token: Add one mana of any color.\")", "type_line": "Instant", "ast": {"__ast_type__": "CardAST", "name": "An Offer You Can't Refuse", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterSpell", "kind": "counter_spell", "target": {"__ast_type__": "Filter", "base": "spell", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["non-creature"]}, "unless": null}], "layer": null}, "raw": "counter target noncreature spell"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["its controller creates two treasure tokens"], "layer": null}], "layer": null}, "raw": "its controller creates two treasure tokens"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func offerCard(t *testing.T) *Card {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(offerRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("An Offer You Can't Refuse")
	if !ok {
		t.Fatal("row not loaded")
	}
	return &Card{Name: "An Offer You Can't Refuse", Owner: 0, Types: []string{"instant"},
		CMC: 1, Colors: []string{"U"}, ManaCostString: "{U}", AST: ast}
}

func treasuresOf(gs *GameState, seat int) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.Card != nil && p.Card.Name == "Treasure Token" {
			n++
		}
	}
	return n
}

func TestAnOffer_CounteredSpellsControllerGetsTwoTreasures(t *testing.T) {
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active = 3, 1
	opp := &Card{Name: "Opp Sorcery", Owner: 1, Types: []string{"sorcery"}}
	gs.Stack = append(gs.Stack, &StackItem{ID: 77, Controller: 1, Card: opp, Kind: "spell"})
	offer := offerCard(t)
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, offer)
	AddMana(gs, gs.Seats[0], "U", 1, "probe")
	if err := CastSpell(gs, 0, offer, nil); err != nil {
		t.Fatalf("cast: %v", err)
	}
	DrainStack(gs)
	if got := treasuresOf(gs, 1); got != 2 {
		t.Fatalf("countered spell's controller has %d Treasures, want 2", got)
	}
	if got := treasuresOf(gs, 0); got != 0 {
		t.Fatalf("the caster got %d Treasures, want 0", got)
	}
	inGY := false
	for _, c := range gs.Seats[1].Graveyard {
		inGY = inGY || c == opp
	}
	if !inGY {
		t.Fatal("the opponent's spell was not countered")
	}
}

func TestAnOffer_NothingCounteredNoTreasures(t *testing.T) {
	gs := newTestGame(t, 2)
	if !resolveItsControllerTokensResidual(gs, nil, "its controller creates two treasure tokens") {
		t.Fatal("the wording should be recognised")
	}
	if treasuresOf(gs, 0)+treasuresOf(gs, 1) != 0 {
		t.Fatal("Treasures created with nothing countered")
	}
}
