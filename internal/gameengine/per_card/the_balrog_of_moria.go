package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerTheBalrogOfMoria wires The Balrog of Moria:
//
//	Trample, haste
//	When The Balrog of Moria dies, you may exile it. When you do, for each
//	opponent, exile up to one target creature that player controls.
//	Cycling {3}{R}
//	When you cycle this card, create two Treasure tokens.
//
// Not shared: the only card that exiles itself to exile a creature of each
// opponent.
func registerTheBalrogOfMoria(r *Registry) {
	onDeath(r, "The Balrog of Moria", func(gs *gameengine.GameState, p *gameengine.Permanent, _ map[string]interface{}) {
		if !cardInZone(gs.Seats[p.Card.Owner].Graveyard, p.Card) {
			return
		}
		gameengine.MoveCard(gs, p.Card, p.Card.Owner, "graveyard", "exile", "the_balrog_of_moria")
		for _, o := range gs.LivingOpponents(p.Controller) {
			if t := bestCreatureOf(gs, p.Controller, []int{o}, nil); t != nil {
				gameengine.ExilePermanent(gs, t, p)
			}
		}
	})
}
