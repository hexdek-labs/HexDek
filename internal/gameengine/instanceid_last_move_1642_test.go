package gameengine

import (
	"math/rand"
	"strings"
	"testing"
)

// TestZoneConservation_DisappearedNamesLastMove_1642 pins the #1642
// breadcrumb: when a real card vanishes from every zone, the strict
// census message must say where the card was last moved to (and the
// turn/seed), so a rare prod hit can be traced without a replay.
//
// Shape: a 4-seat game, seat 2 discards a card to its graveyard through
// MoveCard, then a buggy path drops it from the graveyard slice without a
// zone change. The message must name hand->graveyard.
func TestZoneConservation_DisappearedNamesLastMove_1642(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(1642)), nil)
	gs.Seed = 1642
	gs.Turn = 7
	c := &Card{Name: "Thassa's Oracle", Owner: 2, Types: []string{"creature"}}
	MintOGInstanceID(gs, c)
	gs.Seats[2].Hand = append(gs.Seats[2].Hand, c)

	MoveCard(gs, c, 2, "hand", "graveyard", "discard")
	if len(gs.Seats[2].Graveyard) != 1 {
		t.Fatalf("setup: card did not reach the graveyard")
	}
	// The bug shape: the card is dropped without a zone record.
	gs.Seats[2].Graveyard = nil

	err, ok := ZoneConservationStrict(gs)
	if !ok || err == nil {
		t.Fatalf("expected a card-disappeared violation, got ok=%v err=%v", ok, err)
	}
	msg := err.Error()
	for _, want := range []string{"card disappeared", "last move hand->graveyard on turn 7", "seed 1642"} {
		if !strings.Contains(msg, want) {
			t.Errorf("violation message missing %q:\n%s", want, msg)
		}
	}
}

// TestZoneConservation_DisappearedFromStack_1642: a spell pushed onto the
// stack and then lost names the hand->stack push.
func TestZoneConservation_DisappearedFromStack_1642(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(1642)), nil)
	c := &Card{Name: "Demonic Consultation", Owner: 1, Types: []string{"instant"}}
	MintOGInstanceID(gs, c)
	PushStackItem(gs, &StackItem{Controller: 1, Card: c})
	gs.Stack = nil

	err, _ := ZoneConservationStrict(gs)
	if err == nil || !strings.Contains(err.Error(), "last move hand->stack") {
		t.Fatalf("expected the hand->stack breadcrumb, got %v", err)
	}
}
