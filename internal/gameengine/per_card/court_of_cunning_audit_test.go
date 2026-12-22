package per_card

import (
	"fmt"
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestCourtOfCunningAudit_MillsAtOwnUpkeep(t *testing.T) {
	for _, want := range []int{2, 10} {
		t.Run(fmt.Sprint(want), func(t *testing.T) {
			gs := newGame(t, 3)
			court := addPerm(gs, 0, "Court of Cunning", "enchantment")
			gameengine.FirePermanentETBTriggers(gs, court)
			if !gameengine.IsMonarch(gs, 0) {
				t.Fatal("Court did not make its controller the monarch")
			}
			if want == 2 {
				gameengine.BecomeMonarch(gs, 1)
			}
			for seat := range gs.Seats {
				for i := range 12 {
					addLibrary(gs, seat, fmt.Sprintf("Card %d", i))
				}
			}
			gs.Active = 1
			gameengine.FirePhaseTriggers(gs, "beginning", "upkeep")
			if len(gs.Seats[1].Graveyard)+len(gs.Seats[2].Graveyard) != 0 {
				t.Fatal("Court milled during an opponent's upkeep")
			}
			gs.Active = 0
			gameengine.FirePhaseTriggers(gs, "beginning", "upkeep")
			for seat := 1; seat <= 2; seat++ {
				if got := len(gs.Seats[seat].Graveyard); got != want {
					t.Errorf("seat %d milled %d, want %d", seat, got, want)
				}
			}
		})
	}
}
