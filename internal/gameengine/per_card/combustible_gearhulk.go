package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerCombustibleGearhulk wires Combustible Gearhulk:
//
//	First strike
//	When this creature enters, target opponent may have you draw three cards.
//	If the player doesn't, you mill three cards, then this creature deals
//	damage to that player equal to the total mana value of those cards.
//
// Not shared: 5 cards let an opponent choose to have you draw, each with
// another alternative.
func registerCombustibleGearhulk(r *Registry) {
	ownETB(r, "Combustible Gearhulk", func(gs *gameengine.GameState, p *gameengine.Permanent) {
		o := highestLifeOpponent(gs, p.Controller)
		if o < 0 {
			return
		}
		// Three random cards deal about 8 damage: a player who can take that
		// denies the cards.
		if gs.Seats[o].Life <= 15 {
			gameengine.DrawCards(gs, p.Controller, 3, p)
			return
		}
		dmg := 0
		lib := gs.Seats[p.Controller].Library
		for i := 0; i < 3 && i < len(lib); i++ {
			dmg += cardCMC(lib[i])
		}
		gameengine.MillBatch(gs, []int{p.Controller}, 3, p)
		damagePlayer(gs, o, dmg, p.Card.DisplayName())
	})
}
