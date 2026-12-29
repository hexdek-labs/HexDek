package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerShatterTheSky wires Shatter the Sky:
//
//	Each player who controls a creature with power 4 or greater draws a card.
//	Then destroy all creatures.
//
// Not shared: the only wipe that first draws for players with a big
// creature.
func registerShatterTheSky(r *Registry) {
	r.OnResolve("Shatter the Sky", func(gs *gameengine.GameState, it *gameengine.StackItem) {
		src := spellAsSource(it)
		var all []*gameengine.Permanent
		for _, i := range gs.LivingSeats() {
			big := false
			for _, p := range gs.Seats[i].Battlefield {
				if p != nil && p.IsCreature() && !p.PhasedOut {
					all = append(all, p)
					big = big || gs.PowerOf(p) >= 4
				}
			}
			if big {
				gameengine.DrawCards(gs, i, 1, src)
			}
		}
		gameengine.DestroyPermanents(gs, all, src, true)
	})
	castUseful("Shatter the Sky", func(gs *gameengine.GameState, seat int, _ *gameengine.Card) bool {
		mine, most := 0, 0
		for _, i := range gs.LivingSeats() {
			n := 0
			for _, p := range gs.Seats[i].Battlefield {
				if p != nil && p.IsCreature() && !p.PhasedOut {
					n += gs.PowerOf(p)
				}
			}
			if i == seat {
				mine = n
			} else if n > most {
				most = n
			}
		}
		return most >= mine+4
	})
}
