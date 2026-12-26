package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestCardFindings_Kardur(t *testing.T) {
	for _, seats := range []int{2, 4} {
		gs := newGame(t, seats)
		gs.Turn = 5
		k := addPerm(gs, 0, "Kardur, Doomscourge", "creature")
		k.Card.BasePower = 4
		k.Card.BaseToughness = 3
		kardurETBGoadFlag(gs, k)
		// New creature enters AFTER the ETB; source is no longer in play.
		gs.Seats[0].Battlefield = nil
		p := addPerm(gs, 1, "New creature", "creature")
		p.Card.BasePower = 2
		p.Card.BaseToughness = 2
		p.SummoningSick = false
		tapped := addPerm(gs, 1, "Tapped creature", "creature")
		tapped.Card.BasePower = 2
		tapped.Card.BaseToughness = 2
		tapped.Tapped = true
		tapped.SummoningSick = false
		gs.Active = 1
		gs.Seats[1].Hat = &testHat{}
		gs.InvalidateCharacteristicsCache()
		attackers := gameengine.DeclareAttackers(gs, 1)
		if len(attackers) != 1 || attackers[0] != p {
			t.Errorf("AUDIT_MISMATCH: seats=%d declared %d attackers, want only the new untapped creature", seats, len(attackers))
			continue
		}
		def, ok := gameengine.AttackerDefender(p)
		if !ok || (seats == 2 && def != 0) || (seats == 4 && def == 0) {
			t.Errorf("AUDIT_MISMATCH: seats=%d defender=%d, valid=%t", seats, def, ok)
		}
		if gameengine.IsGoaded(p, gs.Turn) {
			t.Error("AUDIT_MISMATCH: attack requirement incorrectly stamped as actual goad")
		}
	}
}

func TestCardFindings_KardurExpiry(t *testing.T) {
	gs := newGame(t, 3)
	gs.Turn = 3
	k := addPerm(gs, 0, "Kardur, Doomscourge", "creature")
	kardurETBGoadFlag(gs, k)
	p := addPerm(gs, 1, "Attacker", "creature")
	p.SummoningSick = false
	p.Card.BasePower = 2
	p.Card.BaseToughness = 2
	gs.Active = 1
	if !gameengine.MustAttackIfAble(gs, p) {
		t.Error("AUDIT_MISMATCH: missing requirement before source's next turn")
	}
	gs.Turn++
	gs.Active = 0
	gameengine.UntapAll(gs, 0)
	gs.Turn++
	gs.Active = 1
	if gameengine.MustAttackIfAble(gs, p) {
		t.Error("AUDIT_MISMATCH: requirement survived source's next turn")
	}
}
