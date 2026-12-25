package per_card

import "testing"

// Tape r7 g605: Gimbal counted "Treasure" (one token maker's name) and
// "Treasure Token" (the CR 111.4 default name) as two different names.
func TestGimbalR7_TreasureNamesCountOnce(t *testing.T) {
	gs := newGame(t, 2)
	for _, n := range []string{"Treasure", "Treasure Token", "Gremlin Token"} {
		addPerm(gs, 0, n, "token", "artifact")
	}
	addPerm(gs, 0, "Sol Ring", "artifact") // not a token
	if got := gimbalDistinctArtifactTokenNames(gs, 0); got != 2 {
		t.Fatalf("distinct artifact token names = %d, want 2 (Treasure, Gremlin)", got)
	}
}
