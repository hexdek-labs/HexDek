package gameengine

import "testing"

// #1483: a projected loop with a negative per-cycle permanent delta used to
// truncate the seat's battlefield slice, deleting the last N permanents (real
// cards included) from every zone with no cease record.

func seedShrinkingLoop(gs *GameState, startPerms int, drainSeat int) *loopDetector {
	ld := newLoopDetector()
	for i := 0; i < loopMinReps*2; i++ {
		ld.prints = append(ld.prints, loopFingerprint(7))
		snap := loopSnapshot{life: make([]int, len(gs.Seats)), perms: make([]int, len(gs.Seats))}
		for s := range gs.Seats {
			snap.life[s] = 20
			snap.perms[s] = len(gs.Seats[s].Battlefield)
		}
		snap.perms[0] = startPerms - i
		if drainSeat >= 0 {
			snap.life[drainSeat] = 40 - i
		}
		ld.snapshots = append(ld.snapshots, snap)
	}
	return ld
}

func loopTestPerm(gs *GameState, name string, token bool) *Permanent {
	types := []string{"creature"}
	if token {
		types = []string{"token", "creature"}
	}
	c := &Card{Name: name, Owner: 0, Types: types}
	p := &Permanent{Card: c, Controller: 0, Owner: 0}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, p)
	return p
}

func TestLoopShortcut_NegativeDelta_RemovesTokensBeforeRealCards(t *testing.T) {
	gs := NewGameState(2, nil, nil)
	loopTestPerm(gs, "Real A", false)
	loopTestPerm(gs, "Tok 1", true)
	loopTestPerm(gs, "Tok 2", true)
	realB := loopTestPerm(gs, "Real B", false)
	// Seat 1 loses 1 life a cycle with 2 life left: 2 cycles, 2 removals.
	gs.Seats[1].Life = 2
	ld := seedShrinkingLoop(gs, 10, 1)
	if !ld.projectAndApply(gs) {
		t.Fatal("expected loop projection")
	}
	bf := gs.Seats[0].Battlefield
	if len(bf) != 2 {
		t.Fatalf("want 2 permanents left, got %d", len(bf))
	}
	found := false
	for _, p := range bf {
		if p == realB {
			found = true
		}
		if p.IsToken() {
			t.Fatalf("token %s should have been removed before real cards", p.Card.Name)
		}
	}
	if !found {
		t.Fatal("Real B vanished: the projection removed a real card while tokens were available")
	}
}

func TestLoopShortcut_NegativeDelta_RealCardsGoToGraveyard(t *testing.T) {
	gs := NewGameState(2, nil, nil)
	a := loopTestPerm(gs, "Real A", false)
	b := loopTestPerm(gs, "Real B", false)
	ld := seedShrinkingLoop(gs, 10, -1)
	if !ld.projectAndApply(gs) {
		t.Fatal("expected loop projection")
	}
	if len(gs.Seats[0].Battlefield) != 0 {
		t.Fatalf("want empty battlefield, got %d", len(gs.Seats[0].Battlefield))
	}
	gy := gs.Seats[0].Graveyard
	in := func(c *Card) bool {
		for _, g := range gy {
			if g == c {
				return true
			}
		}
		return false
	}
	if !in(a.Card) || !in(b.Card) {
		t.Fatalf("removed real cards must land in the owner's graveyard, graveyard=%v", gy)
	}
}
