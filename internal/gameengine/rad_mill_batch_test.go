package gameengine

import "testing"

func TestRadiation_MillReplacementsAndGroupedEvent(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Active = 1
	addTestPerm(gs, 0, "The Water Crystal", "artifact", "legendary")

	seat := gs.Seats[1]
	seat.Flags["rad_counters"] = 2
	seat.Library = millLib(1, 8)
	for _, index := range []int{0, 2, 4} {
		seat.Library[index].Types = []string{"land"}
	}

	FireRadCounterTriggers(gs)

	if got := len(seat.Graveyard); got != 6 {
		t.Errorf("radiation with The Water Crystal milled %d cards, want 6", got)
	}
	if got := seat.StartingLife - seat.Life; got != 3 {
		t.Errorf("life lost from nonland cards = %d, want 3", got)
	}
	if got := seat.Flags["rad_counters"]; got != 0 {
		t.Errorf("remaining rad counters = %d, want 0", got)
	}
	if got := countEventsOfKind(gs, "mill_batch"); got != 1 {
		t.Errorf("radiation published %d grouped mill events, want 1", got)
	}
}
