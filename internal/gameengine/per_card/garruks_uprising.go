package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerGarruksUprising wires Garruk's Uprising:
//
//	When this enchantment enters, if you control a creature with power 4 or
//	greater, draw a card.
//	Creatures you control have trample.
//	Whenever a creature you control with power 4 or greater enters, draw a
//	card.
//
// Not shared: 5 cards draw for a creature with power N, each on another
// event; the parser drops the condition here.
func registerGarruksUprising(r *Registry) {
	r.OnTriggerIf("Garruk's Uprising", "permanent_etb", func(gs *gameengine.GameState, p *gameengine.Permanent, _ map[string]interface{}) {
		gameengine.DrawCards(gs, p.Controller, 1, p)
	}, func(gs *gameengine.GameState, p *gameengine.Permanent, ctx map[string]interface{}) bool {
		e, _ := ctx["perm"].(*gameengine.Permanent)
		if e == p {
			for _, q := range gs.Seats[p.Controller].Battlefield {
				if q != nil && q.IsCreature() && !q.PhasedOut && gs.PowerOf(q) >= 4 {
					return true
				}
			}
			return false
		}
		return e != nil && e.Controller == p.Controller && e.IsCreature() && gs.PowerOf(e) >= 4
	})
}
