package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerRuinGrinder wires Ruin Grinder:
//
//	Menace
//	When this creature dies, each player may discard their hand and draw seven
//	cards.
//	Mountaincycling {2}
//
// Not shared: 7 cards offer everyone a new hand; the choice for each player
// is in the card (see also Snort).
func registerRuinGrinder(r *Registry) {
	onDeath(r, "Ruin Grinder", func(gs *gameengine.GameState, p *gameengine.Permanent, _ map[string]interface{}) {
		for _, i := range gs.LivingSeats() {
			limit := 4
			if i == p.Controller {
				limit = 6
			}
			if len(gs.Seats[i].Hand) <= limit && len(gs.Seats[i].Library) > 7 {
				discardHandSnapshot(gs, i)
				gameengine.DrawCards(gs, i, 7, p)
			}
		}
	})
}
