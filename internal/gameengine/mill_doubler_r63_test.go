package gameengine

// r63 — mill doublers (CR §614 / Bruvac the Grandiloquent). "If an opponent
// would mill one or more cards, they mill twice that many cards instead." The
// parser emits Bruvac's clause as a generic if_intervening_tail the engine
// never consumed, so opponent mills were NOT doubled. The doubler is applied at
// the mill AMOUNT in resolveMill.

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

func millLib(seat, n int) []*Card {
	out := make([]*Card, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, &Card{Name: "Lib", Owner: seat, Types: []string{"creature"}})
	}
	return out
}

// Bruvac doubles the mill count for opponents of its controller.
func TestMillDoubler_CountOpponentsOnly(t *testing.T) {
	gs := NewGameState(2, rand.New(rand.NewSource(1)), nil)
	gs.Seats[0].Battlefield = []*Permanent{{
		Card: &Card{Name: "Bruvac the Grandiloquent", Owner: 0, Types: []string{"creature", "legendary"}},
		Controller: 0, Owner: 0, Counters: map[string]int{}, Flags: map[string]int{},
	}}
	if got := fireMillCountEvent(gs, 1, 1, nil).Count(); got != 2 {
		t.Fatalf("Bruvac should double its opponent's mill (seat 1): count=%d, want 2", got)
	}
	if got := fireMillCountEvent(gs, 0, 1, nil).Count(); got != 1 {
		t.Fatalf("Bruvac must not double its controller's own mill (seat 0): count=%d, want 1", got)
	}
}

func TestMillCountReplacement_RecordsAddEvenWhenCountDoubles(t *testing.T) {
	gs := newTestGame(t, 2)
	addTestPerm(gs, 0, "The Water Crystal", "artifact")

	ev := fireMillCountEvent(gs, 1, 4, nil)
	if ev.Count() != 8 || len(ev.AppliedChain) != 1 {
		t.Fatalf("mill count=%d replacement chain=%v, want 8 with one replacement", ev.Count(), ev.AppliedChain)
	}
	ref := ev.AppliedChain[0]
	if ref.Modification != ReplacementOpAdd || ref.CountBefore != 4 || ref.CountAfter != 8 {
		t.Fatalf("replacement=%+v, want an addition from 4 to 8", ref)
	}
}

// End-to-end: an opponent of Bruvac's controller milled for 3 mills 6.
func TestMillDoubler_OpponentMillDoubled(t *testing.T) {
	gs := NewGameState(2, rand.New(rand.NewSource(1)), nil)
	// Seat 0 controls Bruvac and the mill source.
	gs.Seats[0].Battlefield = []*Permanent{{
		Card: &Card{Name: "Bruvac the Grandiloquent", Owner: 0, Types: []string{"creature", "legendary"}},
		Controller: 0, Owner: 0, Counters: map[string]int{}, Flags: map[string]int{},
	}}
	src := &Permanent{
		Card: &Card{Name: "Mind Sculpt", Owner: 0, Types: []string{"sorcery"}},
		Controller: 0, Owner: 0, Counters: map[string]int{}, Flags: map[string]int{},
	}
	gs.Seats[1].Library = millLib(1, 8)

	// Untargeted "mill 3" → defaults to the opponent (seat 1).
	resolveMill(gs, src, &gameast.Mill{Count: *gameast.NumInt(3), Target: gameast.Filter{Base: "opponent"}})

	if got := len(gs.Seats[1].Graveyard); got != 6 {
		t.Fatalf("Bruvac should double opponent mill 3 → 6: graveyard=%d", got)
	}
	if got := len(gs.Seats[1].Library); got != 2 {
		t.Fatalf("opponent library should be 8-6=2 after doubled mill; got %d", got)
	}
}

// Without Bruvac the same mill is undoubled (3), proving the doubler is the cause.
func TestMillDoubler_NoBruvacUndoubled(t *testing.T) {
	gs := NewGameState(2, rand.New(rand.NewSource(1)), nil)
	src := &Permanent{
		Card: &Card{Name: "Mind Sculpt", Owner: 0, Types: []string{"sorcery"}},
		Controller: 0, Owner: 0, Counters: map[string]int{}, Flags: map[string]int{},
	}
	gs.Seats[1].Library = millLib(1, 8)

	resolveMill(gs, src, &gameast.Mill{Count: *gameast.NumInt(3), Target: gameast.Filter{Base: "opponent"}})

	if got := len(gs.Seats[1].Graveyard); got != 3 {
		t.Fatalf("without a doubler, mill 3 → 3: graveyard=%d", got)
	}
}

func TestMillDoubler_PhasedOutBruvacDoesNotDouble(t *testing.T) {
	gs := newTestGame(t, 2)
	bruvac := addTestPerm(gs, 0, "Bruvac the Grandiloquent", "creature", "legendary")
	bruvac.PhasedOut = true
	gs.Seats[1].Library = millLib(1, 8)
	src := &Permanent{Card: &Card{Name: "Mind Sculpt"}, Controller: 0}
	mill := &gameast.Mill{Count: *gameast.NumInt(2), Target: gameast.Filter{Base: "opponent"}}

	resolveMill(gs, src, mill)
	if got := len(gs.Seats[1].Graveyard); got != 2 {
		t.Fatalf("mill with phased-out Bruvac moved %d cards, want 2", got)
	}

	bruvac.PhasedOut = false
	resolveMill(gs, src, mill)
	if got := len(gs.Seats[1].Graveyard); got != 6 {
		t.Fatalf("after Bruvac phases in, total milled is %d, want 6", got)
	}
}
