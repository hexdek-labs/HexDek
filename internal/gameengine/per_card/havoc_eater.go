package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerHavocEater wires Havoc Eater:
//
//	Flying
//	When this creature enters, for each opponent, goad up to one target
//	creature that opponent controls. Put X +1/+1 counters on this creature,
//	where X is the total power of creatures goaded this way.
//
// Not shared: 5 cards goad per opponent, each with another follow-up.
func registerHavocEater(r *Registry) {
	ownETB(r, "Havoc Eater", func(gs *gameengine.GameState, p *gameengine.Permanent) {
		x := 0
		for _, o := range gs.LivingOpponents(p.Controller) {
			if t := bestCreatureOf(gs, p.Controller, []int{o}, nil); t != nil {
				gameengine.GoadCreature(gs, p.Controller, t)
				x += gs.PowerOf(t)
			}
		}
		putCounters(gs, p, "+1/+1", x)
	})
}
