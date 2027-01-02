package gameengine

import (
	"math/rand"
	"testing"
)

// Mox Opal makes no mana without metalcraft (three or more artifacts), as
// ApplyArtifactMana already knew; the response-mana estimate counted it,
// so a seat with Mox Opal and Lion's Eye Diamond looked able to cast a
// one-mana spell (MAS recorder, idle and discard: Mana Vault). Four seats.
func TestResponseManaEstimate_MoxOpalNeedsMetalcraft(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(131)), nil)
	seat := gs.Seats[0]
	addBattlefield(gs, 0, "Mox Opal", 0, 0, "artifact", "legendary")
	addBattlefield(gs, 0, "Lion's Eye Diamond", 0, 0, "artifact")
	est := AvailableResponseManaEstimate(gs, seat)
	if got := est.Total(); got != 0 {
		t.Fatalf("two artifacts: no metalcraft, no mana; estimate %d", got)
	}
	addBattlefield(gs, 0, "Ornithopter", 0, 2, "artifact", "creature")
	est = AvailableResponseManaEstimate(gs, seat)
	if got := est.Total(); got != 1 {
		t.Fatalf("three artifacts: Mox Opal taps for one; estimate %d", got)
	}
}
