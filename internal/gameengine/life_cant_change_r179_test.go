package gameengine

import (
	"math/rand"
	"testing"
)

// life_cant_change_r179_test.go — regressions for #1119, item 1.
//
// per_card/game_changers.go:181 (Teferi's Protection) sets
// Flags["life_cant_change"] alongside protection_from_everything. The
// protection half was read; the life half was read NOWHERE under any
// spelling, so drains, "each opponent loses N life", pay-life costs and
// Bolas's Citadel all still moved the life total under Teferi's.

func lifeLockGame(t *testing.T) *GameState {
	t.Helper()
	gs := NewGameState(2, rand.New(rand.NewSource(1119)), nil)
	for _, s := range gs.Seats {
		if s.Flags == nil {
			s.Flags = map[string]int{}
		}
		s.Life = 40
	}
	return gs
}

func TestR179_LifeCantChangeBlocksLoss(t *testing.T) {
	gs := lifeLockGame(t)
	gs.Seats[0].Flags["life_cant_change"] = 1

	LoseLife(gs, 0, 7, "drain")
	if gs.Seats[0].Life != 40 {
		t.Errorf("life = %d after a 7 loss under the lock, want 40", gs.Seats[0].Life)
	}
}

func TestR179_LifeCantChangeBlocksGain(t *testing.T) {
	gs := lifeLockGame(t)
	gs.Seats[0].Flags["life_cant_change"] = 1

	if got := GainLife(gs, 0, 5, "lifelink"); got != 0 {
		t.Errorf("GainLife reported %d gained under the lock, want 0", got)
	}
	if gs.Seats[0].Life != 40 {
		t.Errorf("life = %d after a 5 gain under the lock, want 40", gs.Seats[0].Life)
	}
}

// "Can't CHANGE" is symmetric. A guard that only blocked loss would leave
// the card strictly better than printed, which is the same class of error
// as unleash applying its upside and not its cost.
func TestR179_LockIsSymmetric(t *testing.T) {
	gs := lifeLockGame(t)
	gs.Seats[0].Flags["life_cant_change"] = 1
	// ASYMMETRIC amounts on purpose. An earlier version used 11 and 11,
	// which nets to the starting total whether or not the guard exists —
	// it passed with the guard stubbed out and therefore tested nothing.
	// 11 up then 7 down reaches 44 unguarded and 40 guarded.
	GainLife(gs, 0, 11, "x")
	if gs.Seats[0].Life != 40 {
		t.Fatalf("life = %d after the gain alone under the lock, want 40", gs.Seats[0].Life)
	}
	LoseLife(gs, 0, 7, "y")
	if gs.Seats[0].Life != 40 {
		t.Errorf("life = %d after an 11 gain and a 7 loss under the lock, want 40", gs.Seats[0].Life)
	}
}

// Over-correction guard: the lock must be per-seat. Without this, a guard
// keyed on the wrong seat (or on gs-level state) passes everything above
// while freezing the whole table.
func TestR179_LockDoesNotLeakToOtherSeats(t *testing.T) {
	gs := lifeLockGame(t)
	gs.Seats[0].Flags["life_cant_change"] = 1

	LoseLife(gs, 1, 6, "drain")
	if gs.Seats[1].Life != 34 {
		t.Errorf("seat 1 life = %d, want 34 — the lock leaked across seats", gs.Seats[1].Life)
	}
	if got := GainLife(gs, 1, 3, "x"); got != 3 {
		t.Errorf("seat 1 gained %d, want 3", got)
	}
}

// And the plain unlocked case must still work, or every test above passes
// against a guard that simply returns early for everyone.
func TestR179_UnlockedSeatChangesNormally(t *testing.T) {
	gs := lifeLockGame(t)
	LoseLife(gs, 0, 9, "drain")
	if gs.Seats[0].Life != 31 {
		t.Errorf("life = %d after a 9 loss with no lock, want 31", gs.Seats[0].Life)
	}
	if got := GainLife(gs, 0, 4, "x"); got != 4 || gs.Seats[0].Life != 35 {
		t.Errorf("gained %d, life %d; want 4 and 35", got, gs.Seats[0].Life)
	}
}

// Clearing the flag restores normal behaviour — Teferi's Protection ends.
func TestR179_LockLiftsWhenCleared(t *testing.T) {
	gs := lifeLockGame(t)
	gs.Seats[0].Flags["life_cant_change"] = 1
	LoseLife(gs, 0, 5, "drain")
	delete(gs.Seats[0].Flags, "life_cant_change")
	LoseLife(gs, 0, 5, "drain")
	if gs.Seats[0].Life != 35 {
		t.Errorf("life = %d; want 40 while locked then 35 once lifted", gs.Seats[0].Life)
	}
}
