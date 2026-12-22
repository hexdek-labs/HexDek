package tournament

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

type openingMulliganHat struct {
	gameengine.Hat
	remaining int
}

func (*openingMulliganHat) ObserveEvent(*gameengine.GameState, int, *gameengine.Event) {}

func (h *openingMulliganHat) ChooseMulligan(_ *gameengine.GameState, _ int, _ []*gameengine.Card) bool {
	if h.remaining == 0 {
		return false
	}
	h.remaining--
	return true
}

func (*openingMulliganHat) ChooseBottomCards(_ *gameengine.GameState, _ int, hand []*gameengine.Card, count int) []*gameengine.Card {
	return append([]*gameengine.Card(nil), hand[len(hand)-count:]...)
}

func TestMultiplayerOpeningMulligan_FirstMulliganIsFree(t *testing.T) {
	for _, tc := range []struct{ seats, mulligans, want int }{
		{4, 1, 7}, {4, 2, 6}, {2, 1, 6}, {4, 8, 0},
	} {
		gs := gameengine.NewGameStateSeeded(tc.seats, 265102, nil)
		seat := gs.Seats[0]
		for range 20 {
			seat.Library = append(seat.Library, &gameengine.Card{Name: "Island"})
		}
		seat.Hat = &openingMulliganHat{remaining: tc.mulligans}
		RunLondonMulligan(gs, 0)
		if got := len(seat.Hand); got != tc.want || got+len(seat.Library) != 20 {
			t.Fatalf("%d seats, %d mulligans: hand=%d library=%d, want hand=%d and 20 total",
				tc.seats, tc.mulligans, got, len(seat.Library), tc.want)
		}
	}
}
