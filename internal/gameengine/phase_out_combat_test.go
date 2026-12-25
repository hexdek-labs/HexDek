package gameengine

import "testing"

// CR 506.4 / 702.26b: a permanent that phases out is removed from combat
// and treated as though it doesn't exist. A blocker phased out before
// damage (Teferi's Protection, Clever Concealment) must not be dealt
// combat damage, and a phased-out attacker deals none. Prod logged the
// PhasedOutExclusion invariant (a phased-out creature with marked damage)
// about once a day from exactly this.
func TestPhaseOut_BlockerTakesNoCombatDamage(t *testing.T) {
	gs := newFixtureGame(t)
	gs.Turn, gs.Active = 3, 0
	atk := addBattlefield(gs, 0, "Attacker", 4, 4, "creature")
	blk := addBattlefield(gs, 1, "Blocker", 2, 2, "creature")
	setPermFlag(atk, flagAttacking, true)
	setAttackerDefender(atk, 1)
	setPermFlag(blk, flagBlocking, true)
	blockers := map[*Permanent][]*Permanent{atk: {blk}}

	PhaseOut(gs, blk)
	if blk.IsBlocking() {
		t.Fatal("a phased-out creature is still blocking (CR 506.4)")
	}
	DealCombatDamageStep(gs, []*Permanent{atk}, blockers, false)
	if blk.MarkedDamage != 0 {
		t.Fatalf("phased-out blocker was dealt %d combat damage", blk.MarkedDamage)
	}
	if atk.MarkedDamage != 0 {
		t.Fatalf("phased-out blocker dealt %d combat damage", atk.MarkedDamage)
	}
}

func TestPhaseOut_AttackerDealsNoCombatDamage(t *testing.T) {
	gs := newFixtureGame(t)
	gs.Turn, gs.Active = 3, 0
	atk := addBattlefield(gs, 0, "Attacker", 4, 4, "creature")
	setPermFlag(atk, flagAttacking, true)
	setAttackerDefender(atk, 1)
	life := gs.Seats[1].Life

	PhaseOut(gs, atk)
	if atk.IsAttacking() {
		t.Fatal("a phased-out creature is still attacking (CR 506.4)")
	}
	DealCombatDamageStep(gs, []*Permanent{atk}, map[*Permanent][]*Permanent{}, false)
	if gs.Seats[1].Life != life {
		t.Fatalf("phased-out attacker dealt %d combat damage", life-gs.Seats[1].Life)
	}
}

// Damage marked before a creature phases out stays until cleanup (CR
// 514.2), so it is not a PhasedOutExclusion violation; damage dealt while
// phased out is.
func TestPhasedOutExclusion_OnlyDamageWhilePhasedOut(t *testing.T) {
	gs := newFixtureGame(t)
	c := addBattlefield(gs, 0, "Evolution Sage", 3, 2, "creature")
	c.MarkedDamage = 1
	PhaseOut(gs, c)
	if err := checkPhasedOutExclusion(gs); err != nil {
		t.Fatalf("damage marked before phasing out flagged: %v", err)
	}
	c.MarkedDamage = 2
	if err := checkPhasedOutExclusion(gs); err == nil {
		t.Fatal("damage dealt while phased out was not flagged")
	}
}
