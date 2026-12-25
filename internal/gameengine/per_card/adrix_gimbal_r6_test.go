package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r6 g501/g503: with Adrix and Nev, Gimbal's end-step Gremlin was
// doubled after the fact, the extra copy got none of Gimbal's X +1/+1
// counters, and it died at 0/0.
func TestAdrixGimbal_DoubledGremlinsAllGetCounters(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	adrix := addPerm(gs, 0, "Adrix and Nev, Twincasters", "creature", "legendary", "merfolk", "wizard")
	gameengine.FirePermanentETBTriggers(gs, adrix)
	gimbal := addPerm(gs, 0, "Gimbal, Gremlin Prodigy", "creature", "legendary", "gremlin")
	// One other artifact token so X >= 1.
	gameengine.CreateCreatureToken(gs, 0, "Thopter Token", []string{"artifact", "creature", "thopter"}, 1, 1)
	gimbalEndStep(gs, gimbal, map[string]interface{}{"active_seat": 0})
	gameengine.StateBasedActions(gs)
	var gremlins []*gameengine.Permanent
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() && p.Card.Name == "Gremlin Token" {
			gremlins = append(gremlins, p)
		}
	}
	if len(gremlins) != 2 {
		t.Fatalf("%d Gremlins survived under Adrix, want 2", len(gremlins))
	}
	for _, g := range gremlins {
		if g.Counters["+1/+1"] < 1 {
			t.Fatal("a doubled Gremlin got no +1/+1 counters")
		}
	}
}
