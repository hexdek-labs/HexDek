package gameengine

import (
	"math/rand"
	"testing"
)

// Live prod CardIdentity "appears in both seat N battlefield and seat N
// battlefield" (~2.5/hour on the grinder). One shape: §800.4a seat
// elimination filtered each battlefield in place while ExpireSourceGrants
// reverted a "while the source remains" control grant inside the same
// loop. ApplyControlChange removed the stolen permanent from the slice
// being filtered, shifting the backing array under the filter: the next
// permanent was written into the slice twice. Reproduced by real-deck
// harness seeds 1086 / 2841 (2026-12-24).
func TestSeatElimination_ControlRevertDoesNotDuplicatePermanents(t *testing.T) {
	gs := NewGameState(3, rand.New(rand.NewSource(1)), nil)

	// S: owned by the leaving seat 1, controlled by seat 0 → swept.
	src := addBattlefield(gs, 0, "Stolen Source", 0, 0, "artifact")
	src.Card.Owner = 1
	// T: seat 2's token that seat 0 controls only while S remains.
	tok := addBattlefield(gs, 0, "Borrowed Token", 1, 1, "creature", "token")
	tok.Card.Owner = 2
	RegisterSourceControlGrant(gs, tok, 2, src.Timestamp)
	// L: seat 0's own land — must stay exactly once.
	land := addBattlefield(gs, 0, "Plains", 0, 0, "land")

	HandleSeatElimination(gs, 1)

	count := map[*Permanent]int{}
	for _, s := range gs.Seats {
		for _, p := range s.Battlefield {
			count[p]++
		}
	}
	if count[land] != 1 {
		t.Errorf("Plains is on the battlefield %d times, want 1 (seat 0 battlefield: %v)", count[land], permNames(gs.Seats[0].Battlefield))
	}
	if count[tok] != 1 || tok.Controller != 2 {
		t.Errorf("token listed %d times, controller %d; want once, back with its owner seat 2", count[tok], tok.Controller)
	}
	if count[src] != 0 {
		t.Errorf("the leaving player's permanent is still on the battlefield")
	}
}

func permNames(ps []*Permanent) []string {
	var out []string
	for _, p := range ps {
		out = append(out, p.Card.DisplayName())
	}
	return out
}
