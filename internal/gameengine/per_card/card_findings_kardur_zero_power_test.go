package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
	"testing"
)

func TestCardFindings_KardurZeroPower(t *testing.T) {
	gs := newGame(t, 3)
	gs.Turn = 5
	gs.Active = 1
	k := addPerm(gs, 0, "Kardur, Doomscourge", "creature")
	k.Card.BasePower = 4
	k.Card.BaseToughness = 3
	kardurETBGoadFlag(gs, k)
	p := addPerm(gs, 1, "Zero-power creature", "creature")
	p.Card.BasePower = 0
	p.Card.BaseToughness = 3
	p.SummoningSick = false
	gs.Seats[1].Hat = &testHat{}
	gs.InvalidateCharacteristicsCache()
	a := gameengine.DeclareAttackers(gs, 1)
	if len(a) != 1 || a[0] != p {
		t.Errorf("AUDIT_MISMATCH: zero-power creature can be required to attack; attackers=%d", len(a))
		return
	}
	if d, ok := gameengine.AttackerDefender(p); !ok || d != 2 {
		t.Errorf("AUDIT_MISMATCH: defender=%d valid=%t", d, ok)
	}
}
