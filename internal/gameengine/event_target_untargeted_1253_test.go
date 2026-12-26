package gameengine

import (
	"math/rand"
	"testing"
)

// #1253: untargeted events (cast, stack_push, mulligan, play_land,
// turn_start, ...) left Event.Target at Go's zero value, so the log said
// seat 0 was their target. Seat 2 acts here, in a 4-seat game; no event of
// these kinds may name a target seat, and a draw-step draw names its drawer.
func TestEventTarget_UntargetedKindsCarryMinusOne(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(5)), nil)
	gs.EventPolicy = EventLogFull
	gs.Active = 2
	gs.Phase, gs.Step = "main", "precombat_main"
	for s := 0; s < 4; s++ {
		gs.Seats[s].Library = []*Card{{Name: "Library Card", Owner: s}, {Name: "Library Card 2", Owner: s}}
	}
	spell := &Card{Name: "Grizzly Bears", Owner: 2, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2, CMC: 2, ManaCostString: "{1}{G}"}
	gs.Seats[2].Hand = []*Card{spell}
	AddMana(gs, gs.Seats[2], "G", 2, "test")
	if err := CastSpell(gs, 2, spell, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	DrawForTurn(gs, 2)
	gs.LogEvent(Event{Kind: "mulligan", Seat: 2})
	gs.LogEvent(Event{Kind: "turn_start", Seat: 2})

	untargeted := map[string]bool{"cast": true, "stack_push": true, "stack_resolve": true, "add_mana": true,
		"pay_mana": true, "mulligan": true, "turn_start": true, "priority_pass": true}
	seen := map[string]bool{}
	for _, ev := range gs.EventLog {
		if ev.Kind == "draw" {
			seen["draw"] = true
			if ev.Target != 2 {
				t.Errorf("seat 2's draw-step draw has Target %d, want 2 (the drawer)", ev.Target)
			}
			continue
		}
		if !untargeted[ev.Kind] {
			continue
		}
		seen[ev.Kind] = true
		if ev.Target != -1 {
			t.Errorf("%s by seat %d has Target %d, want -1 (no target seat)", ev.Kind, ev.Seat, ev.Target)
		}
	}
	for _, k := range []string{"cast", "stack_push", "stack_resolve", "draw", "add_mana", "mulligan", "turn_start"} {
		if !seen[k] {
			t.Errorf("no %s event was logged", k)
		}
	}
}
