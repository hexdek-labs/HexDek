package per_card

import (
	"fmt"
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestMaddeningCacophony_OneMillInstruction(t *testing.T) {
	for _, tc := range []struct {
		name  string
		kicks int
		want  [4]int
	}{
		{"unkicked", 0, [4]int{0, 8, 8, 3}},
		{"kicked", 1, [4]int{0, 6, 5, 2}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gs := newGame(t, 4)
			for seat, size := range []int{12, 11, 10, 3} {
				for i := range size {
					addLibrary(gs, seat, fmt.Sprintf("Library card %d/%d", seat, i))
				}
			}
			item := &gameengine.StackItem{
				Card:       &gameengine.Card{Name: maddeningCacophonyName, Types: []string{"sorcery"}},
				Controller: 0,
			}
			gameengine.StampKickResult(item, tc.kicks)
			gameengine.PushStackItem(gs, item)
			gameengine.ResolveStackTop(gs)
			for seat := 1; seat < len(gs.Seats); seat++ {
				if got := len(gs.Seats[seat].Graveyard); got != tc.want[seat] {
					t.Errorf("seat %d milled %d, want %d", seat, got, tc.want[seat])
				}
			}
			if got := len(gs.Seats[0].Library); got != 12 {
				t.Errorf("controller has %d cards left, want 12", got)
			}
			batches := 0
			for _, event := range gs.EventLog {
				if event.Kind == "mill_batch" && event.Source == maddeningCacophonyName {
					batches++
				}
			}
			if batches != 1 {
				t.Errorf("mill batches = %d, want 1", batches)
			}
		})
	}
}
