package gameengine

import (
	"math/rand"
	"testing"
)

// cant_be_sacrificed_r179_test.go — regressions for #1117.
//
// Jon Irenicus, Shattered One gifts a creature to an opponent and marks it
// Flags["cant_be_sacrificed"]. Nothing read that flag, so the restriction
// the card exists to impose did nothing — and the handler logged
// "cant_be_sacrificed: true" in its event map, so the logs agreed it had
// been applied.

func sacGame(t *testing.T) (*GameState, *Permanent) {
	t.Helper()
	gs := NewGameState(2, rand.New(rand.NewSource(1117)), nil)
	p := &Permanent{
		Card: &Card{Name: "Gift Bear", Owner: 0, Types: []string{"creature", "bear"},
			BasePower: 2, BaseToughness: 2},
		Controller: 0, Owner: 0, Flags: map[string]int{}, Counters: map[string]int{},
		Timestamp: gs.NextTimestamp(),
	}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, p)
	return gs, p
}

func onBF1117(gs *GameState, p *Permanent) bool {
	for _, q := range gs.Seats[p.Controller].Battlefield {
		if q == p {
			return true
		}
	}
	return false
}

func TestR179_CantBeSacrificedIsHonoured(t *testing.T) {
	gs, p := sacGame(t)
	p.Flags["cant_be_sacrificed"] = 1

	SacrificePermanent(gs, p, "test")
	if !onBF1117(gs, p) {
		t.Error("a creature flagged cant_be_sacrificed was sacrificed anyway")
	}
}

// Over-correction guard: an unflagged creature must still be sacrificeable.
// Without this, a gate that returned false unconditionally passes above.
func TestR179_UnflaggedCreatureStillSacrifices(t *testing.T) {
	gs, p := sacGame(t)
	SacrificePermanent(gs, p, "test")
	if onBF1117(gs, p) {
		t.Error("an ordinary creature survived sacrifice")
	}
}

// The restriction must NOT leak into destruction. Sacrifice and destroy are
// different actions; a creature that can't be sacrificed can still be
// destroyed, and conflating them would be a new bug in the other direction.
func TestR179_CantBeSacrificedDoesNotBlockDestroy(t *testing.T) {
	gs, p := sacGame(t)
	p.Flags["cant_be_sacrificed"] = 1

	DestroyPermanent(gs, p, nil)
	if onBF1117(gs, p) {
		t.Error("cant_be_sacrificed wrongly prevented DESTRUCTION; it is a sacrifice restriction only")
	}
}

// And it must not be confused with indestructible, which sacrifice
// deliberately bypasses (the comment directly above the new gate says so).
func TestR179_IndestructibleStillSacrifices(t *testing.T) {
	gs, p := sacGame(t)
	p.Flags["indestructible"] = 1

	SacrificePermanent(gs, p, "test")
	if onBF1117(gs, p) {
		t.Error("an indestructible creature survived sacrifice; sacrifice is not destruction")
	}
}
