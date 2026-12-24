package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestTrueScriptures_ChapterTwoGroupsOpponentMill(t *testing.T) {
	gs := newGame(t, 3)
	gs.EventPolicy = gameengine.EventLogFull
	saga := addPerm(gs, 0, "Sheoldred // The True Scriptures", "enchantment")
	saga.Transformed = true
	for _, seat := range []int{1, 2} {
		gs.Seats[seat].Hand = []*gameengine.Card{newCardWithTypes("Discard me", seat, "land")}
		addLibrary(gs, seat, "A", "B", "C", "D")
	}

	sheoldredTSLore(gs, saga, map[string]interface{}{"perm": saga, "chapter": 2})

	for _, seat := range []int{1, 2} {
		if gs.Seats[seat].Turn.Discarded != 1 || gs.Seats[seat].Turn.Milled != 3 {
			t.Fatalf("seat %d should discard one and mill three", seat)
		}
	}
	batches := 0
	for _, event := range gs.EventLog {
		if event.Kind == "mill_batch" {
			batches++
			if event.Amount != 6 {
				t.Fatalf("chapter II mill batch = %d, want 6", event.Amount)
			}
		}
	}
	if batches != 1 {
		t.Fatalf("chapter II produced %d mill batches, want 1", batches)
	}
}
