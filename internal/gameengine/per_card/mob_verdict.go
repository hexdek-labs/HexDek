package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerMobVerdict wires Mob Verdict:
//
//	Secret council — Each player secretly votes for another player, then those
//	votes are revealed. For each vote an opponent received, Mob Verdict deals
//	2 damage to that player and each creature that player controls. For each
//	vote you received, draw a card.
//
// Not shared: the only card with this vote.
func registerMobVerdict(r *Registry) {
	r.OnResolve("Mob Verdict", func(gs *gameengine.GameState, it *gameengine.StackItem) {
		votes := map[int]int{}
		for _, i := range gs.LivingSeats() {
			others := gs.LivingOpponents(i)
			if len(others) == 0 {
				continue
			}
			v := others[rngIntn(gs, len(others))]
			if i == it.Controller {
				v = biggestOpponent(gs, i)
			}
			votes[v]++
		}
		src := spellAsSource(it)
		for _, o := range gs.LivingOpponents(it.Controller) {
			if n := 2 * votes[o]; n > 0 {
				damagePlayer(gs, o, n, it.Card.DisplayName())
				for _, p := range append([]*gameengine.Permanent(nil), gs.Seats[o].Battlefield...) {
					if p != nil && p.IsCreature() && !p.PhasedOut {
						gameengine.DealDamageByPermanent(gs, src, p, n)
					}
				}
			}
		}
		gameengine.DrawCards(gs, it.Controller, votes[it.Controller], src)
	})
}
