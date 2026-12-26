package gameengine

import (
	"math/rand"
	"testing"
)

// Tape r11 g1004: an eliminated player's graveyard kept counting toward
// "all graveyards" values. A player who leaves the game takes their
// cards with them, so their graveyard counts for nothing. Covers the
// Tarmogoyf CDA and the shared all-graveyards counters.

func leftGameGraveyardFixture(t *testing.T) (*GameState, *Permanent) {
	t.Helper()
	gs := NewGameState(4, rand.New(rand.NewSource(11)), nil)
	goyf := addBattlefield(gs, 0, "Tarmogoyf", 0, 1, "creature")
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard,
		&Card{Name: "Lightning Bolt", Owner: 0, Types: []string{"instant"}})
	gs.Seats[2].Graveyard = append(gs.Seats[2].Graveyard,
		&Card{Name: "Elvish Mystic", Owner: 2, Types: []string{"creature"}},
		&Card{Name: "Forest", Owner: 2, Types: []string{"land"}})
	return gs, goyf
}

func TestTarmogoyf_EliminatedSeatGraveyardDoesNotCount(t *testing.T) {
	gs, goyf := leftGameGraveyardFixture(t)
	RegisterTarmogoyf(gs, goyf)
	if p := GetEffectiveCharacteristics(gs, goyf).Power; p != 3 {
		t.Fatalf("setup: Tarmogoyf power %d, want 3", p)
	}
	HandleSeatElimination(gs, 2)
	gs.InvalidateCharacteristicsCache()
	if p := GetEffectiveCharacteristics(gs, goyf).Power; p != 1 {
		t.Fatalf("Tarmogoyf power %d after seat 2 left the game, want 1 (only the instant)", p)
	}
}

func TestAllGraveyardCounters_SkipEliminatedSeat(t *testing.T) {
	gs, goyf := leftGameGraveyardFixture(t)
	HandleSeatElimination(gs, 2)
	if n := countGraveyardCards(gs, goyf, true, false, ""); n != 1 {
		t.Errorf("countGraveyardCards(all) = %d, want 1", n)
	}
	if n := countGraveyardCards(gs, goyf, true, true, ""); n != 0 {
		t.Errorf("countGraveyardCards(all, creatures) = %d, want 0", n)
	}
	if n := countDistinctCardTypesInGraveyards(gs, goyf, true); n != 1 {
		t.Errorf("countDistinctCardTypesInGraveyards(all) = %d, want 1", n)
	}
}
