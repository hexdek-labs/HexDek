package gameengine

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// target_another_extra_1321_test.go — #1321. astload now recovers
// "another" (Extra) for "another target creature you control" when the
// parser dropped it; the target picker must exclude the source for it.

func TestPickTarget_AnotherExtraExcludesSource(t *testing.T) {
	gs := NewGameState(2, rand.New(rand.NewSource(9)), nil)
	mk := func(seat int, name string) *Permanent {
		p := &Permanent{Card: &Card{Name: name, Owner: seat, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2}, Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
		return p
	}
	thief := mk(0, "The Destined Thief")
	mk(1, "Opponent's Bear")
	f := gameast.Filter{Base: "creature", Quantifier: "one", Targeted: true, YouControl: true, Extra: []string{"another"}}

	if ts := PickTarget(gs, thief, f); len(ts) != 0 {
		t.Fatalf("'another target creature you control' with no other own creature picked %s",
			ts[0].Permanent.Card.DisplayName())
	}
	mine := mk(0, "Bear")
	ts := PickTarget(gs, thief, f)
	if len(ts) != 1 || ts[0].Permanent != mine {
		t.Fatalf("want the controller's other creature, got %+v", ts)
	}
}
