package tournament

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tests for the cards the Nelly Borca pilot plan relies on. They need the
// generated card data and skip without it.

// podSwing stages seat 1's attacker hitting seat 0 and seat 2, runs during
// after attackers are declared, then deals combat damage.
func podSwing(t *testing.T, gs *gameengine.GameState, during func(atk0, atk2 *gameengine.Permanent)) (a0, a2 *gameengine.Permanent) {
	t.Helper()
	gs.Active, gs.Phase, gs.Step = 1, "combat", "declare_attackers"
	a0, a2 = podPut(t, gs, 1, "Sun Titan"), podPut(t, gs, 1, "Sun Titan")
	for p, def := range map[*gameengine.Permanent]int{a0: 0, a2: 2} {
		p.Flags["attacking"] = 1
		gameengine.SetAttackerDefender(p, def)
	}
	during(a0, a2)
	drainStack(gs)
	gs.Step = "combat_damage"
	gameengine.DealCombatDamageStep(gs, []*gameengine.Permanent{a0, a2}, nil, false)
	drainStack(gs)
	gameengine.StateBasedActions(gs)
	return a0, a2
}

func podCast(t *testing.T, gs *gameengine.GameState, seat int, name string, targets ...gameengine.Target) *gameengine.Card {
	t.Helper()
	c := podCard(t, name, seat)
	gs.Seats[seat].Hand = append(gs.Seats[seat].Hand, c)
	podMana(gs, seat)
	if err := gameengine.CastSpell(gs, seat, c, targets); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	drainStack(gs)
	return c
}

func podFind(gs *gameengine.GameState, seat int, name string) *gameengine.Permanent {
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.Card != nil && p.Card.DisplayName() == name {
			return p
		}
	}
	return nil
}

func TestPodSelflessSquire(t *testing.T) {
	gs := podGame(t, 1)
	podSwing(t, gs, func(_, _ *gameengine.Permanent) { podCast(t, gs, 0, "Selfless Squire") })
	if gs.Seats[0].Life != 40 {
		t.Errorf("Squire's controller life = %d, want 40", gs.Seats[0].Life)
	}
	if gs.Seats[2].Life != 34 {
		t.Errorf("other defender life = %d, want 34 (Squire protects only its controller)", gs.Seats[2].Life)
	}
	sq := podFind(gs, 0, "Selfless Squire")
	if sq == nil || gs.PowerOf(sq) != 7 {
		t.Fatalf("Squire = %v, want 7/7 after preventing 6", sq)
	}
	gameengine.DealDamage(gs, 0, 3, "burn")
	drainStack(gs)
	if gs.Seats[0].Life != 40 || gs.PowerOf(sq) != 10 {
		t.Errorf("after 3 burn: life %d power %d, want 40 and 10", gs.Seats[0].Life, gs.PowerOf(sq))
	}
	gs.Phase, gs.Step = "ending", "cleanup"
	gameengine.ScanExpiredDurations(gs, gs.Phase, gs.Step)
	gs.Turn++
	gameengine.DealDamage(gs, 0, 3, "burn")
	if gs.Seats[0].Life != 37 {
		t.Errorf("life next turn = %d, want 37 (prevention lasts one turn)", gs.Seats[0].Life)
	}
}

func TestPodDeflectingPalm(t *testing.T) {
	gs := podGame(t, 2)
	podSwing(t, gs, func(_, _ *gameengine.Permanent) { podCast(t, gs, 0, "Deflecting Palm") })
	if gs.Seats[0].Life != 40 || gs.Seats[1].Life != 34 || gs.Seats[2].Life != 34 {
		t.Errorf("life = %d/%d/%d, want 40/34/34", gs.Seats[0].Life, gs.Seats[1].Life, gs.Seats[2].Life)
	}
}

func TestPodComeuppance(t *testing.T) {
	gs := podGame(t, 3)
	a0, a2 := podSwing(t, gs, func(_, _ *gameengine.Permanent) { podCast(t, gs, 0, "Comeuppance") })
	if gs.Seats[0].Life != 40 || gs.Seats[2].Life != 34 {
		t.Errorf("life = %d and %d, want 40 and 34", gs.Seats[0].Life, gs.Seats[2].Life)
	}
	alive := map[*gameengine.Permanent]bool{}
	for _, p := range gs.Seats[1].Battlefield {
		alive[p] = true
	}
	if alive[a0] || !alive[a2] {
		t.Errorf("attacker on us alive=%v (want false), other attacker alive=%v (want true)", alive[a0], alive[a2])
	}
}

func TestPodTakeTheBait(t *testing.T) {
	gs := podGame(t, 4)
	a0, _ := podSwing(t, gs, func(a, _ *gameengine.Permanent) { a.Tapped = true; podCast(t, gs, 0, "Take the Bait") })
	if gs.Seats[0].Life != 40 || gs.Seats[2].Life != 34 {
		t.Errorf("life = %d and %d, want 40 and 34", gs.Seats[0].Life, gs.Seats[2].Life)
	}
	if a0.Tapped || !gameengine.IsGoadedBy(a0, 0, gs.Turn) {
		t.Errorf("attacker tapped=%v goadedByUs=%v, want untapped and goaded", a0.Tapped, gameengine.IsGoadedBy(a0, 0, gs.Turn))
	}
	if len(gs.PendingExtraCombats) == 0 {
		t.Error("no additional combat phase")
	}
}

func TestPodStoneIdolCost(t *testing.T) {
	gs := podGame(t, 5)
	idol := podCard(t, "Ancient Stone Idol", 0)
	for i := 0; i < 3; i++ {
		podPut(t, gs, 1, "Sun Titan").Flags["attacking"] = 1
	}
	if got := gameengine.CalculateTotalCost(gs, idol, 0); got != 7 {
		t.Errorf("cost with three attackers = %d, want 7", got)
	}
}

func TestPodRoguesPassage(t *testing.T) {
	gs := podGame(t, 6)
	rp, big, wall := podPut(t, gs, 0, "Rogue's Passage"), podPut(t, gs, 0, "Sun Titan"), podPut(t, gs, 1, "Wall of Omens")
	podMana(gs, 0)
	if err := gameengine.ActivateAbility(gs, 0, rp, 1, nil); err != nil {
		t.Fatal(err)
	}
	drainStack(gs)
	if gameengine.CanBlockGS(gs, big, wall) {
		t.Error("Sun Titan can still be blocked")
	}
	gs.Phase, gs.Step = "ending", "cleanup"
	gameengine.ScanExpiredDurations(gs, gs.Phase, gs.Step)
	if !gameengine.CanBlockGS(gs, big, wall) {
		t.Error("unblockable did not wear off at end of turn")
	}
}

func TestPodNellyAttack(t *testing.T) {
	gs := podGame(t, 7)
	nelly, titan := podPut(t, gs, 0, "Nelly Borca, Impulsive Accuser"), podPut(t, gs, 1, "Sun Titan")
	gameengine.FireCardTrigger(gs, "creature_attacks", map[string]interface{}{"attacker_perm": nelly, "attacker_seat": 0, "defender_seat": 1})
	drainStack(gs)
	if !gameengine.IsSuspected(titan) || !gameengine.IsGoadedBy(titan, 0, gs.Turn) {
		t.Errorf("suspected=%v goadedByNelly=%v, want both", gameengine.IsSuspected(titan), gameengine.IsGoadedBy(titan, 0, gs.Turn))
	}
	if gameengine.IsGoaded(titan, gs.Turn+4) {
		t.Error("goad must end at Nelly's controller's next turn")
	}
}

func TestPodDisruptDecorum(t *testing.T) {
	gs := podGame(t, 8)
	mine, theirs := podPut(t, gs, 0, "Sun Titan"), podPut(t, gs, 3, "Sun Titan")
	podCast(t, gs, 0, "Disrupt Decorum")
	if gameengine.IsGoaded(mine, gs.Turn) || !gameengine.IsGoadedBy(theirs, 0, gs.Turn) {
		t.Errorf("mine goaded=%v theirs goaded by us=%v", gameengine.IsGoaded(mine, gs.Turn), gameengine.IsGoadedBy(theirs, 0, gs.Turn))
	}
}
