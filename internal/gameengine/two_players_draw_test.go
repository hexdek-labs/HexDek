package gameengine

import (
	"testing"
)

// Tape r12 riders. Rows and helpers: generals_enforcer_tail_test.go.

// g1106 #153: "{2}{W}: Two target players each draw a card" resolved as
// parsed_effect_residual and nobody drew.
func TestR12_GleamingSplendorTwoPlayersDraw(t *testing.T) {
	ast := r12RiderAST(t, "Gleaming Splendor")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 12, 0, "main", "precombat_main"
	gsplen := addBattlefield(gs, 0, "Gleaming Splendor", 0, 0, "enchantment")
	gsplen.Card.AST = ast
	for s := 0; s < 4; s++ {
		for i := 0; i < 3; i++ {
			gs.Seats[s].Library = append(gs.Seats[s].Library, &Card{Name: "Card", Owner: s, Types: []string{"instant"}})
		}
	}
	AddMana(gs, gs.Seats[0], "W", 1, "test")
	AddMana(gs, gs.Seats[0], "C", 2, "test")
	if err := ActivateAbility(gs, 0, gsplen, activatedIdx(ast, 0), nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	drew := 0
	for s := 0; s < 4; s++ {
		drew += len(gs.Seats[s].Hand)
	}
	if drew != 2 {
		t.Fatalf("%d cards drawn in total, want 2 (two target players each draw one)", drew)
	}
}
