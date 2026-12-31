package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Wrath of God ("Destroy all creatures. They can't be regenerated.")
// must not be stopped by a regeneration shield. Regression
// for the r63 regenerate probe: board wipes routed through DestroyPermanent
// (which honors regen), so a creature with a regen shield survived Wrath —
// the "can't be regenerated" clause was a documented no-op.
func TestWrathOfGod_IgnoresRegenerationShield(t *testing.T) {
	gs := newGame(t, 2)
	shielded := addPerm(gs, 0, "Drudge Skeletons", "creature")
	gameengine.GrantRegenerationShield(gs, shielded)
	// A second creature with no shield as a sanity control.
	plain := addPerm(gs, 1, "Grizzly Bears", "creature")

	resolveBoardWipe(t, gs, "Wrath of God", 0)

	for _, p := range gs.Seats[0].Battlefield {
		if p == shielded {
			t.Error("Wrath of God must destroy a regen-shielded creature (can't be regenerated)")
		}
	}
	for _, p := range gs.Seats[1].Battlefield {
		if p == plain {
			t.Error("Wrath of God must destroy the unshielded creature too")
		}
	}
}

// Damnation, the same text in black.
func TestDamnation_IgnoresRegenerationShield(t *testing.T) {
	gs := newGame(t, 4)
	shielded := addPerm(gs, 2, "Drudge Skeletons", "creature")
	gameengine.GrantRegenerationShield(gs, shielded)
	addPerm(gs, 3, "Grizzly Bears", "creature")
	resolveBoardWipe(t, gs, "Damnation", 1)
	for i, s := range gs.Seats {
		if len(s.Battlefield) != 0 {
			t.Fatalf("Damnation: seat %d still has %d creatures (regen shield must not save one)", i, len(s.Battlefield))
		}
	}
}
