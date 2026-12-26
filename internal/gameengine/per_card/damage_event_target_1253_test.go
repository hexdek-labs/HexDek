package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1253 follow-up: a few per_card damage events left Target at its zero
// value and put the damaged creature's controller in Seat, so the log (and
// the AI's political graph, which reads damage Seat -> Target unchecked)
// recorded the victim's controller dealing damage to seat 0. Seat is the
// source's controller, Target the damaged creature's controller.

func damageEvents(gs *gameengine.GameState, source string) []gameengine.Event {
	var out []gameengine.Event
	for _, ev := range gs.EventLog {
		if ev.Kind == "damage" && ev.Source == source {
			out = append(out, ev)
		}
	}
	return out
}

func TestDamageEventTarget_AngerOfTheGods(t *testing.T) {
	gs := newGame(t, 4)
	gs.EventPolicy = gameengine.EventLogFull
	stampCreaturePT(addPerm(gs, 1, "Bear One", "creature"), 2, 2)
	stampCreaturePT(addPerm(gs, 3, "Bear Three", "creature"), 2, 2)
	angerOfTheGodsResolve(gs, &gameengine.StackItem{Controller: 2, Card: &gameengine.Card{Name: "Anger of the Gods", Owner: 2}})
	evs := damageEvents(gs, "Anger of the Gods")
	if len(evs) != 2 {
		t.Fatalf("%d damage events, want 2", len(evs))
	}
	for _, ev := range evs {
		if ev.Seat != 2 || (ev.Target != 1 && ev.Target != 3) {
			t.Errorf("damage event Seat=%d Target=%d, want Seat 2 (Anger's controller) and the creature's controller", ev.Seat, ev.Target)
		}
	}
}

func TestDamageEventTarget_Abrade(t *testing.T) {
	gs := newGame(t, 4)
	gs.EventPolicy = gameengine.EventLogFull
	stampCreaturePT(addPerm(gs, 3, "Bear Three", "creature"), 2, 2)
	abradeResolve(gs, &gameengine.StackItem{Controller: 2, Card: &gameengine.Card{Name: "Abrade", Owner: 2}})
	evs := damageEvents(gs, "Abrade")
	if len(evs) != 1 {
		t.Fatalf("%d damage events, want 1", len(evs))
	}
	if evs[0].Seat != 2 || evs[0].Target != 3 {
		t.Errorf("Abrade's damage event Seat=%d Target=%d, want Seat 2 and Target 3", evs[0].Seat, evs[0].Target)
	}
}
