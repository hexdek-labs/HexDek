package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r7 g604: Cosmogoyf ("power is equal to the number of cards you own
// in exile and its toughness is equal to that number plus 1") died to the
// toughness-0 SBA twice. The self_calculated_pt parser set only the power
// half and didn't know "cards you own in exile".

func selfCalcPerm(gs *GameState, name, raw string) *Permanent {
	p := addBattlefield(gs, 0, name, 0, 0, "creature")
	p.Card.AST = &gameast.CardAST{Name: name, Abilities: []gameast.Ability{
		&gameast.Static{Modification: &gameast.Modification{ModKind: "self_calculated_pt", Args: []interface{}{raw}}, Raw: raw},
	}}
	registerASTStaticEffects(gs, p)
	gs.InvalidateCharacteristicsCache()
	return p
}

func TestSelfCalcPT_CosmogoyfToughnessIsCountPlusOne(t *testing.T) {
	gs := newTestGame(t, 2)
	goyf := selfCalcPerm(gs, "Cosmogoyf",
		"~'s power is equal to the number of cards you own in exile and its toughness is equal to that number plus 1")
	if p, tg := gs.PowerOf(goyf), gs.ToughnessOf(goyf); p != 0 || tg != 1 {
		t.Fatalf("Cosmogoyf with nothing exiled is %d/%d, want 0/1", p, tg)
	}
	gs.Seats[0].Exile = append(gs.Seats[0].Exile, &Card{Name: "A", Owner: 0})
	gs.Seats[1].Exile = append(gs.Seats[1].Exile, &Card{Name: "B", Owner: 0}, &Card{Name: "C", Owner: 1})
	gs.InvalidateCharacteristicsCache()
	if p, tg := gs.PowerOf(goyf), gs.ToughnessOf(goyf); p != 2 || tg != 3 {
		t.Fatalf("Cosmogoyf with two owned cards in exile is %d/%d, want 2/3", p, tg)
	}
}

func TestSelfCalcPT_LhurgoyfToughnessIsCountPlusOne(t *testing.T) {
	gs := newTestGame(t, 2)
	gs.Seats[1].Graveyard = append(gs.Seats[1].Graveyard, &Card{Name: "Bear", Owner: 1, Types: []string{"creature"}})
	goyf := selfCalcPerm(gs, "Lhurgoyf",
		"~'s power is equal to the number of creature cards in all graveyards and its toughness is equal to that number plus 1")
	if p, tg := gs.PowerOf(goyf), gs.ToughnessOf(goyf); p != 1 || tg != 2 {
		t.Fatalf("Lhurgoyf with one creature card in graveyards is %d/%d, want 1/2", p, tg)
	}
}
