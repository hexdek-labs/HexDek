package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r8 g706: Surrak, the Hunt Caller's formidable ("if creatures you
// control have total power 8 or greater, target creature you control gains
// haste") logged condition_unrecognized and granted nothing with total
// power 10 on the board.
func TestFormidableCondition_TotalPower(t *testing.T) {
	gs := newTestGame(t, 2)
	surrak := addBattlefield(gs, 0, "Surrak, the Hunt Caller", 5, 4, "creature")
	addBattlefield(gs, 0, "Starfield Mystic", 2, 2, "creature")
	cond := &gameast.Condition{Kind: "if", Args: []interface{}{"creatures you control have total power 8 or greater"}}
	if evalCondition(gs, surrak, cond) {
		t.Fatal("total power 7: formidable should be off")
	}
	addBattlefield(gs, 0, "Rafiq", 3, 3, "creature")
	gs.InvalidateCharacteristicsCache()
	if !evalCondition(gs, surrak, cond) {
		t.Fatal("total power 10: formidable should be on")
	}
}
