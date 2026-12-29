package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerSlithermuse wires Slithermuse:
//
//	When this creature leaves the battlefield, choose an opponent. If that
//	player has more cards in hand than you, draw cards equal to the
//	difference.
//	Evoke {3}{U}
//
// Not shared: 10 cards draw "the difference", each comparing something else.
func registerSlithermuse(r *Registry) {
	r.OnTriggerIf("Slithermuse", "permanent_ltb", func(gs *gameengine.GameState, p *gameengine.Permanent, _ map[string]interface{}) {
		most := 0
		for _, o := range gs.LivingOpponents(p.Controller) {
			if n := len(gs.Seats[o].Hand); n > most {
				most = n
			}
		}
		if d := most - len(gs.Seats[p.Controller].Hand); d > 0 {
			gameengine.DrawCards(gs, p.Controller, d, p)
		}
	}, eventIsOwn)
}
