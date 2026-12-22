package tournament

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestMultiplayerOpeningDraw_StartingPlayerDraws(t *testing.T) {
	for _, seats := range []int{2, 4} {
		gs := gameengine.NewGameStateSeeded(seats, 265102, nil)
		gs.Active = 0
		gs.LogEvent(gameengine.Event{Kind: "game_start", Seat: gs.Active})
		for _, seat := range gs.Seats {
			seat.Life = 40
			for range 10 {
				seat.Library = append(seat.Library, &gameengine.Card{Name: "Island", Types: []string{"land"}})
			}
		}
		RunLondonMulligan(gs, 0)
		takeTurnImpl(gs, nil)
		draws := 0
		for _, event := range gs.EventLog {
			if event.Kind == "draw" && event.Seat == 0 && event.Details["rule"] == "504.1" {
				draws++
			}
		}
		want := 0
		if seats == 4 {
			want = 1
		}
		if draws != want {
			t.Errorf("%d seats: starting player drew %d cards on turn one, want %d", seats, draws, want)
		}
	}
}
