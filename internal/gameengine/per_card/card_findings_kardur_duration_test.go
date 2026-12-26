package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
	"testing"
)

func TestCardFindings_KardurDeparture(t *testing.T) {
	for _, extra := range []bool{false, true} {
		t.Run(map[bool]string{false: "normal_rotation", true: "owed_extra_turn"}[extra], func(t *testing.T) {
			gs := newGame(t, 4)
			gs.Turn, gs.Active = 5, 0
			k := addPerm(gs, 0, "Kardur, Doomscourge", "creature")
			kardurETBGoadFlag(gs, k)
			// Model a departure after the effect has resolved. The next turn
			// boundary, not the removal of the permanent/player, ends it.
			gs.Active = 1
			if extra {
				gameengine.GrantExtraTurn(gs, 0)
			}
			gs.Seats[0].Battlefield = nil
			gs.Seats[0].Lost = true
			gs.Seats[0].LeftGame = true
			p := addPerm(gs, 1, "Attacker", "creature")
			p.Card.BasePower, p.Card.BaseToughness = 2, 2
			p.SummoningSick = false
			gs.Active = 1
			if !gameengine.MustAttackIfAble(gs, p) {
				t.Error("AUDIT_MISMATCH: departure prematurely ended an until-next-turn requirement")
			}
			if extra {
				gameengine.AdvanceActiveSeat(gs)
				if gs.Active != 2 {
					t.Fatalf("expected next living player 2, got %d", gs.Active)
				}
			} else {
				gameengine.GrantExtraTurn(gs, 2)
				gameengine.AdvanceActiveSeat(gs)
				if gs.Active != 2 {
					t.Fatalf("expected extra turn for seat 2, got %d", gs.Active)
				}
				q := addPerm(gs, 2, "Other attacker", "creature")
				if !gameengine.MustAttackIfAble(gs, q) {
					t.Error("AUDIT_MISMATCH: unrelated extra turn expired requirement")
				}
				gs.Active = 3
				gameengine.AdvanceActiveSeat(gs)
				if gs.Active != 1 {
					t.Fatalf("expected wrap past departed player to seat 1, got %d", gs.Active)
				}
			}
			// Recheck from seat 1 after the scheduled boundary.
			gs.Active = 1
			if gameengine.MustAttackIfAble(gs, p) {
				t.Error("AUDIT_MISMATCH: requirement survived departed player's scheduled turn")
			}
		})
	}
}

func TestCardFindings_KardurOverlappingControllers(t *testing.T) {
	gs := newGame(t, 4)
	gs.Turn = 5
	for _, seat := range []int{0, 2} {
		k := addPerm(gs, seat, "Kardur, Doomscourge", "creature")
		kardurETBGoadFlag(gs, k)
	}
	p := addPerm(gs, 1, "Attacker", "creature")
	p.Card.BasePower, p.Card.BaseToughness = 2, 2
	p.SummoningSick = false
	gs.Active = 1
	gs.Seats[1].Hat = &testHat{}
	gs.InvalidateCharacteristicsCache()
	a := gameengine.DeclareAttackers(gs, 1)
	if len(a) != 1 {
		t.Fatalf("AUDIT_MISMATCH: expected one required attacker, got %d", len(a))
	}
	def, ok := gameengine.AttackerDefender(p)
	if !ok || def != 3 {
		t.Errorf("AUDIT_MISMATCH: avoid both imposing players: defender=%d", def)
	}
	gs.Active = 0
	gs.Turn++
	gameengine.UntapAll(gs, 0)
	gs.Active = 1
	if !gameengine.MustAttackIfAble(gs, p) {
		t.Error("AUDIT_MISMATCH: one controller's expiry erased another's requirement")
	}
	gs.Active = 2
	gs.Turn++
	gameengine.UntapAll(gs, 2)
	gs.Active = 1
	if gameengine.MustAttackIfAble(gs, p) {
		t.Error("AUDIT_MISMATCH: requirement persisted after both expiries")
	}
}
