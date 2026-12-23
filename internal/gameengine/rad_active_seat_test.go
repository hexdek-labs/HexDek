package gameengine

import "testing"

func TestRadTrigger_OnlyActivePlayerMills(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Active = 2
	for i, seat := range gs.Seats {
		seat.Flags = map[string]int{"rad_counters": 2}
		seat.Library = []*Card{
			{Name: "Mountain", Owner: i, Types: []string{"land"}},
			{Name: "Lightning Bolt", Owner: i, Types: []string{"instant"}},
			{Name: "Giant Growth", Owner: i, Types: []string{"instant"}},
		}
	}

	FireRadCounterTriggers(gs)

	for i, seat := range gs.Seats {
		wantMilled, wantLifeLost, wantRads := 0, 0, 2
		if i == gs.Active {
			wantMilled, wantLifeLost, wantRads = 2, 1, 1
		}
		if got := len(seat.Graveyard); got != wantMilled {
			t.Errorf("seat %d: milled %d, want %d", i, got, wantMilled)
		}
		if got := len(seat.Library); got != 3-wantMilled {
			t.Errorf("seat %d: library has %d cards, want %d", i, got, 3-wantMilled)
		}
		if got := seat.StartingLife - seat.Life; got != wantLifeLost {
			t.Errorf("seat %d: lost %d life, want %d", i, got, wantLifeLost)
		}
		if got := seat.Flags["rad_counters"]; got != wantRads {
			t.Errorf("seat %d: has %d rad counters, want %d", i, got, wantRads)
		}
	}
}
