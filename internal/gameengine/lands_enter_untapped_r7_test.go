package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r7 g604: with Horizon Explorer ("Lands you control enter
// untapped") out, Opulent Palace ("This land enters tapped") still entered
// tapped. AST shapes from the prod dataset.

func tappedLand(gs *GameState, seat int, name string) *Permanent {
	p := addBattlefield(gs, seat, name, 0, 0, "land")
	p.Card.AST = &gameast.CardAST{Name: name, Abilities: []gameast.Ability{
		&gameast.Static{Modification: &gameast.Modification{ModKind: "self_enters_tapped"}, Raw: "this land enters tapped"},
	}}
	return p
}

func horizonExplorer(gs *GameState, seat int) *Permanent {
	p := addBattlefield(gs, seat, "Horizon Explorer", 3, 4, "creature")
	p.Card.AST = &gameast.CardAST{Name: "Horizon Explorer", Abilities: []gameast.Ability{
		&gameast.Static{Modification: &gameast.Modification{ModKind: "lands_enter_untapped"}, Raw: "lands you control enter untapped"},
	}}
	return p
}

func TestLandsEnterUntapped_HorizonExplorer(t *testing.T) {
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active, gs.Phase = 3, 0, "main"
	horizonExplorer(gs, 0)
	land := tappedLand(gs, 0, "Opulent Palace")
	FirePermanentETBTriggers(gs, land)
	if land.Tapped {
		t.Fatal("Opulent Palace entered tapped although Horizon Explorer says lands you control enter untapped")
	}
}

func TestLandsEnterUntapped_OnlyYourLands(t *testing.T) {
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active, gs.Phase = 3, 1, "main"
	horizonExplorer(gs, 0)
	land := tappedLand(gs, 1, "Opulent Palace")
	FirePermanentETBTriggers(gs, land)
	if !land.Tapped {
		t.Fatal("an opponent's tapland should still enter tapped")
	}
}
