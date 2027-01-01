package gameengine

import (
	"math/rand"
	"testing"
)

// "At the beginning of your next main phase" (Mana Drain) registered a
// delayed trigger whose timing nothing matched, so it never fired. Four
// seats.
func TestNextMainPhaseDelayed_NextTurnsMain(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(603)), nil)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 5, 0, "main", "precombat_main"
	fired := 0
	gs.RegisterDelayedTrigger(&DelayedTrigger{TriggerAt: "your_next_main_phase", ControllerSeat: 1, OneShot: true,
		EffectFn: func(*GameState) { fired++ }})
	gs.Phase, gs.Step = "main", "postcombat_main"
	FireDelayedTriggers(gs, gs.Phase, gs.Step)
	if fired != 0 {
		t.Fatal("not on another player's main phase")
	}
	gs.Turn, gs.Active, gs.Phase, gs.Step = 6, 1, "main", "precombat_main"
	FireDelayedTriggers(gs, gs.Phase, gs.Step)
	if fired != 1 {
		t.Fatalf("fires at its controller's next main phase, fired=%d", fired)
	}
	gs.Phase, gs.Step = "main", "postcombat_main"
	FireDelayedTriggers(gs, gs.Phase, gs.Step)
	if fired != 1 {
		t.Fatal("only once")
	}
}

// Created in its controller's own first main phase, the next main phase is
// that turn's postcombat main.
func TestNextMainPhaseDelayed_SameTurnPostcombat(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(604)), nil)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 5, 2, "main", "precombat_main"
	fired := 0
	gs.RegisterDelayedTrigger(&DelayedTrigger{TriggerAt: "your_next_main_phase", ControllerSeat: 2, OneShot: true,
		EffectFn: func(*GameState) { fired++ }})
	FireDelayedTriggers(gs, gs.Phase, gs.Step)
	if fired != 0 {
		t.Fatal("not in the main phase it was created in")
	}
	gs.Phase, gs.Step = "main", "postcombat_main"
	FireDelayedTriggers(gs, gs.Phase, gs.Step)
	if fired != 1 {
		t.Fatalf("fires at this turn's postcombat main, fired=%d", fired)
	}
}
