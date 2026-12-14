package gameengine

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// DrainStack's recursion guard (stack.go: `drain_depth > maxDrainRecursion`)
// truncates the stack with `gs.Stack = gs.Stack[:0]` and returns. Every OTHER
// truncation site in the engine — loop_shortcut.go's three projectAndApply
// breaks — calls evacuateStackSpellsToGraveyard first, because a real (non-copy)
// spell card sitting on the stack is a REAL CARD: dropping the slice without
// rehoming it deletes the card from the game and trips ZoneConservation
// ("real cards disappeared"), the exact r44/game-420 cluster.
//
// The recursion guard was missed by that sweep. It is also completely silent —
// no guard event, no log line — so its firing is unobservable in production and
// a grep of server.log for it can only ever return zero. Absence of the signal
// is not absence of the event.
func TestDrainStack_RecursionGuardDoesNotDeleteRealCards(t *testing.T) {
	rng := rand.New(rand.NewSource(177))
	gs := NewGameState(4, rng, nil)

	bolt := &Card{Name: "Lightning Bolt", Owner: 0, Types: []string{"instant"}}
	growth := &Card{Name: "Giant Growth", Owner: 2, Types: []string{"instant"}}

	gs.Stack = append(gs.Stack,
		&StackItem{Controller: 0, Card: bolt, Effect: &gameast.Reanimate{}, Kind: "spell"},
		&StackItem{Controller: 2, Card: growth, Effect: &gameast.Reanimate{}, Kind: "spell"},
	)

	// Drive drain_depth to the cap so the very next DrainStack entry trips
	// the recursion guard.
	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	gs.Flags["drain_depth"] = maxDrainRecursion

	DrainStack(gs)

	if len(gs.Stack) != 0 {
		t.Fatalf("precondition: recursion guard should have truncated the stack, got %d items", len(gs.Stack))
	}

	inGraveyard := func(seat int, c *Card) bool {
		for _, g := range gs.Seats[seat].Graveyard {
			if g == c {
				return true
			}
		}
		return false
	}

	if !inGraveyard(0, bolt) {
		t.Errorf("Lightning Bolt vanished: not on the stack and not in seat 0's graveyard — "+
			"the recursion guard deleted a real card (graveyard has %d cards)", len(gs.Seats[0].Graveyard))
	}
	if !inGraveyard(2, growth) {
		t.Errorf("Giant Growth vanished: not on the stack and not in seat 2's graveyard — "+
			"the recursion guard deleted a real card (graveyard has %d cards)", len(gs.Seats[2].Graveyard))
	}
}

// The same guard must be observable. Without an emitted guard event the
// liveness/cap-contract scanners cannot see it at all, which is how it survived
// the r41 "exited SILENTLY with items still on the stack" sweep that fixed the
// sibling drain_iteration_cap site twelve lines below it.
func TestDrainStack_RecursionGuardIsObservable(t *testing.T) {
	rng := rand.New(rand.NewSource(178))
	gs := NewGameState(4, rng, nil)

	card := &Card{Name: "Shock", Owner: 1, Types: []string{"instant"}}
	gs.Stack = append(gs.Stack, &StackItem{
		Controller: 1, Card: card, Effect: &gameast.Reanimate{}, Kind: "spell",
	})
	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	gs.Flags["drain_depth"] = maxDrainRecursion

	DrainStack(gs)

	var found bool
	for _, e := range gs.EventLog {
		if e.Kind == "loop_guard_fired" {
			if d, ok := e.Details["guard"].(string); ok && d == "drain_recursion_cap" {
				found = true
				break
			}
		}
	}
	if !found {
		t.Error("recursion guard fired but emitted no loop_guard_fired event — " +
			"its firing is invisible to liveness auditing and to server.log")
	}
}
