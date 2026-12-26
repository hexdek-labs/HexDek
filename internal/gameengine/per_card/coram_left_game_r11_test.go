package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r11 g1004 #1480: S2 was eliminated, but S2's graveyard (holding an
// 8/8 Platinum Emperion) kept giving Coram +8/+0 for the rest of the
// game. A player who leaves the game takes their graveyard with them.
func TestCoramR11_EliminatedSeatGraveyardDoesNotCount(t *testing.T) {
	gs, coram := coramR10Game(t)
	if p := gs.PowerOf(coram); p != 8 {
		t.Fatalf("setup: Coram's power is %d, want 8", p)
	}
	gameengine.HandleSeatElimination(gs, 2)
	gs.InvalidateCharacteristicsCache()
	if p := gs.PowerOf(coram); p != 0 {
		t.Fatalf("Coram's power is %d after the 8/8's owner left the game, want 0", p)
	}
}
