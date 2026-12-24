package gameengine

import (
	"math/rand"
	"testing"
)

// The tap sees every logged event with the live state, under every
// retention policy, and a rollout clone does not inherit it.
func TestEventTap_SeesEveryEventWithLiveState(t *testing.T) {
	for _, pol := range []EventLogPolicy{EventLogFull, EventLogRing, EventLogNone} {
		gs := NewGameState(2, rand.New(rand.NewSource(1)), nil)
		gs.EventPolicy = pol
		var kinds []string
		var lifeSeen []int
		gs.EventTap = func(g *GameState, ev *Event) {
			kinds = append(kinds, ev.Kind)
			lifeSeen = append(lifeSeen, g.Seats[0].Life)
		}
		gs.Seats[0].Life = 37
		gs.LogEvent(Event{Kind: "a", Seat: 0, Target: -1})
		gs.Seats[0].Life = 30
		gs.LogEvent(Event{Kind: "b", Seat: 0, Target: -1})
		if len(kinds) != 2 || kinds[0] != "a" || kinds[1] != "b" {
			t.Fatalf("policy %q: tap saw %v, want [a b]", pol, kinds)
		}
		if lifeSeen[0] != 37 || lifeSeen[1] != 30 {
			t.Fatalf("policy %q: tap saw life %v, want [37 30]", pol, lifeSeen)
		}
	}
}

func TestEventTap_NotCopiedToRolloutClone(t *testing.T) {
	gs := NewGameState(2, rand.New(rand.NewSource(1)), nil)
	n := 0
	gs.EventTap = func(*GameState, *Event) { n++ }
	clone := gs.CloneForRollout(rand.New(rand.NewSource(2)))
	clone.LogEvent(Event{Kind: "rollout_only", Seat: 0, Target: -1})
	if n != 0 {
		t.Fatalf("rollout clone event reached the real game's tap (%d calls)", n)
	}
	gs.LogEvent(Event{Kind: "real", Seat: 0, Target: -1})
	if n != 1 {
		t.Fatalf("tap calls = %d, want 1", n)
	}
}
