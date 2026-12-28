package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1937 — every "whenever this or another creature you control dies"
// watcher sees each creature that dies in the same event as itself, wherever
// it sits on the battlefield (CR 603.10a). Production path: the registered
// per-card handlers and Wrath of God's handler (destroy all creatures in one
// instruction), four seats. Zulaport Cutthroat is the mas-benchmark board
// `all-die-together`; Cruel Celebrant is the sibling with the same trigger.
func TestSimultaneousDeathWatchers_PerCard(t *testing.T) {
	for _, watcher := range []string{"Zulaport Cutthroat", "Cruel Celebrant"} {
		for pos, where := range []string{"first", "middle", "last"} {
			t.Run(watcher+"/"+where, func(t *testing.T) {
				gs := newGame(t, 4)
				for i := range gs.Seats {
					gs.Seats[i].Life = 40
				}
				for i := 0; i < 3; i++ {
					name := "Bear"
					if i == pos {
						name = watcher
					}
					p := addPerm(gs, 0, name, "creature")
					p.Card.BasePower, p.Card.BaseToughness = 1, 1
				}
				opp := addPerm(gs, 1, "Opposing Bear", "creature")
				opp.Card.BasePower, opp.Card.BaseToughness = 2, 2

				wrathOfGodResolve(gs, &gameengine.StackItem{Controller: 1})
				gameengine.StateBasedActions(gs)
				gameengine.DrainStack(gs)

				for i, s := range gs.Seats {
					if len(s.Battlefield) != 0 {
						t.Fatalf("seat %d still has %d permanents", i, len(s.Battlefield))
					}
				}
				// Three of its controller's creatures died together (the
				// opposing one doesn't count: "you control").
				if gs.Seats[0].Life != 43 {
					t.Errorf("%s (%s): controller at %d life, want 43 (three triggers)", watcher, where, gs.Seats[0].Life)
				}
				for i := 1; i < 4; i++ {
					if gs.Seats[i].Life != 37 {
						t.Errorf("%s (%s): seat %d at %d life, want 37", watcher, where, i, gs.Seats[i].Life)
					}
				}
			})
		}
	}
}
