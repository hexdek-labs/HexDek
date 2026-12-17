package gameengine

import (
	"math/rand"
	"testing"
)

// cant_block_r179_test.go — regressions for #1089 / #1119.
//
// Flags["cant_block"] was written at resolve_helpers.go:1743 and :5186
// plus four per_card handlers, and Flags["unleash_cant_block"] by Exava.
// canBlockProfiled consulted NEITHER, so every creature told it could not
// block blocked anyway — and unleash applied its +1/+1 upside while its
// defining cost went unenforced.

func blockGame(t *testing.T) (*GameState, *Permanent, *Permanent) {
	t.Helper()
	gs := NewGameState(2, rand.New(rand.NewSource(1089)), nil)
	mk := func(seat int, name string) *Permanent {
		p := &Permanent{
			Card: &Card{Name: name, Owner: seat, Types: []string{"creature", "bear"},
				BasePower: 2, BaseToughness: 2},
			Controller: seat, Owner: seat, Flags: map[string]int{}, Counters: map[string]int{},
			Timestamp: gs.NextTimestamp(),
		}
		gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
		return p
	}
	return gs, mk(0, "Attacker"), mk(1, "Blocker")
}

// Baseline: an ordinary untapped creature CAN block. Without this, every
// assertion below passes against a guard that refuses everything.
func TestR179_OrdinaryCreatureCanBlock(t *testing.T) {
	gs, a, b := blockGame(t)
	if !CanBlockGS(gs, a, b) {
		t.Fatal("an ordinary untapped creature cannot block; fixture or guard is wrong")
	}
}

func TestR179_CantBlockFlagIsHonoured(t *testing.T) {
	gs, a, b := blockGame(t)
	b.Flags["cant_block"] = 1
	if CanBlockGS(gs, a, b) {
		t.Error("a creature flagged cant_block was allowed to block")
	}
}

// Unleash's cost. Exava sets this when the creature takes its +1/+1
// counter; the upside was applied and the cost was not.
func TestR179_UnleashCantBlockIsHonoured(t *testing.T) {
	gs, a, b := blockGame(t)
	b.Flags["unleash_cant_block"] = 1
	if CanBlockGS(gs, a, b) {
		t.Error("an unleashed creature was allowed to block")
	}
}

// The restriction is on the BLOCKER, not the attacker. A guard that read
// the wrong permanent would pass both tests above while silently making
// attackers unblockable.
func TestR179_RestrictionDoesNotApplyToTheAttacker(t *testing.T) {
	gs, a, b := blockGame(t)
	a.Flags["cant_block"] = 1
	if !CanBlockGS(gs, a, b) {
		t.Error("cant_block on the ATTACKER wrongly prevented a legal block")
	}
}

// Clearing it restores blocking — the restriction is usually until end of
// turn and must lift.
func TestR179_CantBlockLiftsWhenCleared(t *testing.T) {
	gs, a, b := blockGame(t)
	b.Flags["cant_block"] = 1
	if CanBlockGS(gs, a, b) {
		t.Fatal("setup: flag not honoured")
	}
	delete(b.Flags, "cant_block")
	if !CanBlockGS(gs, a, b) {
		t.Error("blocking did not resume after the restriction was cleared")
	}
}
