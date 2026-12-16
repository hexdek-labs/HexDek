package gameengine

import (
	"math/rand"
	"testing"
)

// prevention_expiry_r179_test.go — regressions for issue #1089.
//
// PreventionShield carried NO duration field, and cleanupShields removed
// only shields already marked Consumed. A "prevent the next N damage that
// would be dealt to X this turn" shield that was never fully used
// therefore persisted for the rest of the game.
//
// Rasputin Dreamweaver is the live case: its printed text is "Prevent the
// next 1 damage that would be dealt to Rasputin this turn", and it enters
// with seven dream counters, so each unused activation left a permanent
// shield behind.

func preventionGame(t *testing.T) *GameState {
	t.Helper()
	gs := NewGameState(2, rand.New(rand.NewSource(1089)), nil)
	gs.Turn = 5
	return gs
}

func TestR179_ThisTurnShieldExpiresAtCleanup(t *testing.T) {
	gs := preventionGame(t)
	AddPreventionShield(gs, PreventionShield{
		TargetSeat:       0,
		Amount:           3,
		SourceCard:       "Test Fog",
		OneShot:          true,
		ExpiresEndOfTurn: true,
	})
	if len(gs.PreventionShields) != 1 {
		t.Fatalf("setup: %d shields, want 1", len(gs.PreventionShields))
	}

	ScanExpiredDurations(gs, "ending", "cleanup")

	if len(gs.PreventionShields) != 0 {
		t.Errorf("a \"this turn\" shield survived cleanup: %d remain", len(gs.PreventionShields))
	}
}

// The shield must still WORK during its own turn — an expiry that fires
// too early is a different bug, not a fix.
func TestR179_ThisTurnShieldStillPreventsBeforeCleanup(t *testing.T) {
	gs := preventionGame(t)
	gs.Seats[0].Life = 40
	AddPreventionShield(gs, PreventionShield{
		TargetSeat:       0,
		Amount:           3,
		SourceCard:       "Test Fog",
		OneShot:          true,
		ExpiresEndOfTurn: true,
	})

	got := PreventDamageToPlayer(gs, 0, 3, nil)
	if got != 0 {
		t.Errorf("shield let %d of 3 damage through before cleanup, want 0", got)
	}
}

// A shield with its own expiry mechanism must SURVIVE cleanup. The One
// Ring's protection is "until your next turn" and its delayed trigger
// marks its own shields Consumed at that boundary; reaping it here would
// cut the protection short by a full turn cycle.
func TestR179_SelfExpiringShieldSurvivesCleanup(t *testing.T) {
	gs := preventionGame(t)
	AddPreventionShield(gs, PreventionShield{
		TargetSeat: 0,
		Amount:     -1,
		SourceCard: "The One Ring",
		// ExpiresEndOfTurn deliberately false.
	})

	ScanExpiredDurations(gs, "ending", "cleanup")

	if len(gs.PreventionShields) != 1 {
		t.Errorf("The One Ring's \"until your next turn\" shield was reaped at end of turn; "+
			"%d remain, want 1", len(gs.PreventionShields))
	}
}

// AddPreventionShield must stamp the turn, so the sweep can distinguish a
// shield created this turn from one that already survived a boundary.
func TestR179_ShieldRecordsCreatedTurn(t *testing.T) {
	gs := preventionGame(t)
	AddPreventionShield(gs, PreventionShield{TargetSeat: 0, Amount: 1, SourceCard: "X"})
	if got := gs.PreventionShields[0].CreatedTurn; got != 5 {
		t.Errorf("CreatedTurn = %d, want 5", got)
	}
}

// An explicit CreatedTurn from a caller is not overwritten.
func TestR179_ExplicitCreatedTurnIsPreserved(t *testing.T) {
	gs := preventionGame(t)
	AddPreventionShield(gs, PreventionShield{TargetSeat: 0, Amount: 1, SourceCard: "X", CreatedTurn: 2})
	if got := gs.PreventionShields[0].CreatedTurn; got != 2 {
		t.Errorf("CreatedTurn = %d, want the caller's 2", got)
	}
}

// The headline: seven unused Rasputin activations must not leave seven
// permanent shields. Exercises the real volume, not a single shield.
func TestR179_SevenUnusedShieldsAllExpire(t *testing.T) {
	gs := preventionGame(t)
	for i := 0; i < 7; i++ {
		AddPreventionShield(gs, PreventionShield{
			TargetSeat:       -1,
			Amount:           1,
			SourceCard:       "Rasputin Dreamweaver",
			OneShot:          true,
			ExpiresEndOfTurn: true,
		})
	}
	if len(gs.PreventionShields) != 7 {
		t.Fatalf("setup: %d shields, want 7", len(gs.PreventionShields))
	}

	ScanExpiredDurations(gs, "ending", "cleanup")

	if n := len(gs.PreventionShields); n != 0 {
		t.Errorf("%d of 7 unused Rasputin shields persisted past end of turn", n)
	}
}

// Cleanup must only run at the cleanup step — a shield must survive the
// end step, which is a different boundary.
func TestR179_ShieldSurvivesEndStep(t *testing.T) {
	gs := preventionGame(t)
	AddPreventionShield(gs, PreventionShield{
		TargetSeat: 0, Amount: 3, SourceCard: "Test Fog", ExpiresEndOfTurn: true,
	})
	ScanExpiredDurations(gs, "ending", "end")
	if len(gs.PreventionShields) != 1 {
		t.Errorf("shield reaped at the END step rather than cleanup; %d remain, want 1",
			len(gs.PreventionShields))
	}
}
