package tournament

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestTakeTurn_BloodchiefQuestCounterOncePerEndStep(t *testing.T) {
	for _, tc := range []struct {
		name string
		loss [2]int
		want int
	}{
		{name: "one qualifying opponent", loss: [2]int{2, 0}, want: 1},
		{name: "two qualifying opponents", loss: [2]int{2, 2}, want: 1},
		{name: "loss below threshold for each opponent", loss: [2]int{1, 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const controller = 3
			gs := gameengine.NewGameStateSeeded(4, 4101, nil)
			gs.Active = 0
			for _, seat := range gs.Seats {
				seat.Life = 40
			}
			gs.Seats[0].Library = []*gameengine.Card{{Name: "Forest", Types: []string{"land"}}}
			ascension := &gameengine.Permanent{
				Card: &gameengine.Card{
					Name:  "Bloodchief Ascension",
					Owner: controller,
					Types: []string{"enchantment"},
				},
				Owner:      controller,
				Controller: controller,
				Counters:   map[string]int{},
				Flags:      map[string]int{},
			}
			gs.Seats[controller].Battlefield = append(gs.Seats[controller].Battlefield, ascension)

			applied := false
			TakeTurnWithHook(gs, func(gs *gameengine.GameState) {
				if applied || gs.Step != "precombat_main" {
					return
				}
				applied = true
				for i, loss := range tc.loss {
					if loss > 0 {
						gameengine.LoseLife(gs, i+1, loss, "Test life loss")
					}
				}
			})

			if !applied {
				t.Fatal("turn did not reach precombat main")
			}
			if got := ascension.Counters["quest"]; got != tc.want {
				t.Errorf("quest counters after one end step: got %d, want %d", got, tc.want)
			}
		})
	}
}
