package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r2 g101 #945/#951: Cyclonic Rift targeted Lord of the Nazgûl and
// bounced a Talisman — the handler ignored the chosen target.
func TestCyclonicRift_BouncesTheChosenTarget(t *testing.T) {
	gs := newGame(t, 2)
	first := addPerm(gs, 1, "Talisman", "artifact")
	lord := addPerm(gs, 1, "Lord of the Nazgul", "creature")
	item := &gameengine.StackItem{
		Controller: 0,
		Card:       &gameengine.Card{Name: "Cyclonic Rift", Owner: 0, Types: []string{"instant"}},
		Targets:    []gameengine.Target{{Kind: gameengine.TargetKindPermanent, Permanent: lord, Seat: 1}},
	}
	gameengine.InvokeResolveHook(gs, item)
	for _, p := range gs.Seats[1].Battlefield {
		if p == lord {
			t.Fatal("the chosen target is still on the battlefield")
		}
	}
	found := false
	for _, p := range gs.Seats[1].Battlefield {
		if p == first {
			found = true
		}
	}
	if !found {
		t.Fatal("Rift bounced a permanent it did not target")
	}
}

func TestCyclonicRift_IllegalTargetDoesNothing(t *testing.T) {
	gs := newGame(t, 2)
	addPerm(gs, 1, "Talisman", "artifact")
	gone := &gameengine.Permanent{Card: &gameengine.Card{Name: "Gone", Owner: 1, Types: []string{"creature"}}, Controller: 1, Owner: 1}
	item := &gameengine.StackItem{
		Controller: 0,
		Card:       &gameengine.Card{Name: "Cyclonic Rift", Owner: 0, Types: []string{"instant"}},
		Targets:    []gameengine.Target{{Kind: gameengine.TargetKindPermanent, Permanent: gone, Seat: 1}},
	}
	gameengine.InvokeResolveHook(gs, item)
	if len(gs.Seats[1].Battlefield) != 1 {
		t.Fatal("Rift bounced something else after its target left")
	}
}
