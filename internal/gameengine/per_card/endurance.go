package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerEndurance wires Endurance:
//
//	Flash
//	Reach
//	When this creature enters, up to one target player puts all the cards from
//	their graveyard on the bottom of their library in a random order.
//	Evoke—Exile a green card from your hand.
//
// Not shared: the only card that puts a graveyard on the bottom of the
// library.
func registerEndurance(r *Registry) {
	ownETB(r, "Endurance", func(gs *gameengine.GameState, p *gameengine.Permanent) {
		best := -1
		for _, o := range gs.LivingOpponents(p.Controller) {
			if n := len(gs.Seats[o].Graveyard); n > 0 && (best < 0 || n > len(gs.Seats[best].Graveyard)) {
				best = o
			}
		}
		if best < 0 {
			return
		}
		cards := append([]*gameengine.Card(nil), gs.Seats[best].Graveyard...)
		rngShuffle(gs, len(cards), func(i, j int) { cards[i], cards[j] = cards[j], cards[i] })
		for _, c := range cards {
			gameengine.MoveCard(gs, c, best, "graveyard", "library_bottom", "endurance")
		}
	})
}
