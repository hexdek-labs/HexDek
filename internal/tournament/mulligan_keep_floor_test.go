package tournament

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// #1197: every London redraw is seven cards, so a hat that judged the
// hand by len(hand) could not tell its first hand from its sixth. A deck
// whose draws kept failing the same keep check was mulliganed all the way
// to a zero-card hand. These libraries fail YggdrasilHat's 7-card checks
// on every draw (all lands = flood, no lands = zero-land), which is the
// worst case for that loop.

func mulliganFloorLibrary(seat int, land bool) []*gameengine.Card {
	lib := make([]*gameengine.Card, 0, 99)
	for i := 0; i < 99; i++ {
		c := &gameengine.Card{Name: "Filler", Owner: seat, CMC: 3}
		if land {
			c.Name = "Wastes"
			c.Types = []string{"land"}
			c.CMC = 0
		} else {
			c.Types = []string{"sorcery"}
		}
		lib = append(lib, c)
	}
	return lib
}

func TestLondonMulligan_YggdrasilNeverMulligansToEmpty_1197(t *testing.T) {
	for _, tc := range []struct {
		name  string
		land  bool
		seats int
	}{
		{"all_lands_4p", true, 4},
		{"no_lands_4p", false, 4},
		{"all_lands_2p", true, 2},
		{"no_lands_2p", false, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gs := gameengine.NewGameState(tc.seats, rand.New(rand.NewSource(7)), nil)
			gs.Seats[0].Library = mulliganFloorLibrary(0, tc.land)
			gs.Seats[0].Hat = hat.NewYggdrasilHatWithNoise(nil, 0, 0)
			RunLondonMulligan(gs, 0)
			seat := gs.Seats[0]
			if got := len(seat.Hand); got < 4 {
				t.Fatalf("kept a %d-card hand; want at least 4 (mulligans taken=%d)",
					got, gs.MulliganHistory[0].MulligansTaken)
			}
			if got := len(seat.Hand) + len(seat.Library); got != 99 {
				t.Fatalf("hand+library = %d, want 99", got)
			}
			if seat.MulliganBottomPending != 0 {
				t.Fatalf("MulliganBottomPending left at %d after the mulligan", seat.MulliganBottomPending)
			}
		})
	}
}

// keepSizeHat records the keep size it was shown on each decision.
type keepSizeHat struct {
	hat.GreedyHat
	seen []int
}

func (h *keepSizeHat) ChooseMulligan(gs *gameengine.GameState, seatIdx int, hand []*gameengine.Card) bool {
	h.seen = append(h.seen, gameengine.OpeningHandKeepSize(gs, seatIdx, hand))
	return len(h.seen) < 4
}

func TestLondonMulligan_HatSeesKeepSize_1197(t *testing.T) {
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(3)), nil)
	gs.Seats[0].Library = mulliganFloorLibrary(0, true)
	h := &keepSizeHat{}
	gs.Seats[0].Hat = h
	RunLondonMulligan(gs, 0)
	// Multiplayer: the first mulligan is free (CR 103.5c), so the second
	// decision is still a seven-card keep.
	want := []int{7, 7, 6, 5}
	if len(h.seen) != len(want) {
		t.Fatalf("decisions = %v, want %v", h.seen, want)
	}
	for i := range want {
		if h.seen[i] != want[i] {
			t.Fatalf("keep sizes shown = %v, want %v", h.seen, want)
		}
	}
	if len(gs.Seats[0].Hand) != 5 {
		t.Fatalf("kept %d cards, want 5", len(gs.Seats[0].Hand))
	}
}
