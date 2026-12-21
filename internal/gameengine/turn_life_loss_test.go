package gameengine

import "testing"

func TestUntapAll_ResetsLifeLossForEverySeat(t *testing.T) {
	gs := newTestGame(t, 4)
	for i, seat := range gs.Seats {
		LoseLife(gs, i, i+2, "previous turn")
		if seat.Turn.LifeLost != i+2 {
			t.Fatalf("seat %d: previous-turn loss was not recorded", i)
		}
	}

	gs.Active = 2
	UntapAll(gs, gs.Active)

	for i, seat := range gs.Seats {
		if seat.Turn.LifeLost != 0 || seat.Flags["life_lost_this_turn"] != 0 || seat.Flags["lost_life_this_turn"] != 0 {
			t.Errorf("seat %d retained previous-turn life loss: counter=%d, flags=%v", i, seat.Turn.LifeLost, seat.Flags)
		}
		if seat.Life != seat.StartingLife-i-2 {
			t.Errorf("seat %d: life = %d after reset, want %d", i, seat.Life, seat.StartingLife-i-2)
		}
	}

	LoseLife(gs, 1, 1, "current turn")
	if seat := gs.Seats[1]; seat.Turn.LifeLost != 1 || seat.Flags["life_lost_this_turn"] != 1 || seat.Flags["lost_life_this_turn"] != 1 {
		t.Error("seat 1 did not record exactly one life lost this turn")
	}
}
