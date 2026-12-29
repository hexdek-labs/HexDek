package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerSpectacularShowdown wires Spectacular Showdown:
//
//	Put a double strike counter on target creature, then goad each creature
//	that had a double strike counter put on it this way.
//	Overload {4}{R}{R}{R}
//
// Not shared: the only card that puts double strike counters and goads.
func registerSpectacularShowdown(r *Registry) {
	r.OnResolve("Spectacular Showdown", func(gs *gameengine.GameState, it *gameengine.StackItem) {
		overloaded, _ := it.CostMeta["overloaded"].(bool)
		hit := func(p *gameengine.Permanent) {
			putCounters(gs, p, "double strike", 1)
			gameengine.GoadCreature(gs, it.Controller, p)
		}
		if !overloaded {
			if t := announcedCreatureOrBest(gs, it, nil); t != nil {
				hit(t)
			}
			return
		}
		for _, i := range gs.LivingSeats() {
			for _, p := range gs.Seats[i].Battlefield {
				if p != nil && p.IsCreature() && !p.PhasedOut {
					hit(p)
				}
			}
		}
	})
	castUseful("Spectacular Showdown", opponentHasCreature)
}
