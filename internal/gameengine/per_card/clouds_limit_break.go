package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerCloudsLimitBreak wires Cloud's Limit Break:
//
//	Tiered
//	• Cross-Slash — {0} — Destroy target tapped creature.
//	• Blade Beam — {1} — Destroy any number of target tapped creatures with
//	different controllers.
//	• Omnislash — {3}{W} — Destroy all tapped creatures.
//
// Not shared: 7 cards are tiered, each tier with its own targets.
func registerCloudsLimitBreak(r *Registry) {
	r.OnResolve("Cloud's Limit Break", cloudsLimitBreak)
	castUseful("Cloud's Limit Break", func(gs *gameengine.GameState, seat int, _ *gameengine.Card) bool {
		return len(tappedOppCreatures(gs, seat)) > 0
	})
}

func tappedOppCreatures(gs *gameengine.GameState, seat int) (out []*gameengine.Permanent) {
	for _, o := range gs.LivingOpponents(seat) {
		if t := bestCreatureOf(gs, seat, []int{o}, func(p *gameengine.Permanent) bool { return p.Tapped }); t != nil {
			out = append(out, t)
		}
	}
	return
}

// cloudsLimitBreak pays for the best tier the caster has mana for: all tapped
// creatures {3}{W}, one per opponent {1}, or a single one {0}.
func cloudsLimitBreak(gs *gameengine.GameState, it *gameengine.StackItem) {
	seat, src := gs.Seats[it.Controller], spellAsSource(it)
	perOpp := tappedOppCreatures(gs, it.Controller)
	if len(perOpp) == 0 {
		return
	}
	var all []*gameengine.Permanent
	mine, theirs := 0, 0
	for _, i := range gs.LivingSeats() {
		for _, p := range gs.Seats[i].Battlefield {
			if p != nil && p.IsCreature() && p.Tapped && !p.PhasedOut {
				all = append(all, p)
				if i == it.Controller {
					mine++
				} else {
					theirs++
				}
			}
		}
	}
	pay := func(n int) bool {
		return gameengine.EnsureTypedPool(seat).Total() >= n && gameengine.PayGenericCost(gs, seat, n, "", "tiered", it.Card.DisplayName())
	}
	if theirs > len(perOpp)+mine && pay(4) {
		gameengine.DestroyPermanents(gs, all, src, true)
		return
	}
	if len(perOpp) > 1 && pay(1) {
		gameengine.DestroyPermanents(gs, perOpp, src, true)
		return
	}
	best := perOpp[0]
	for _, p := range perOpp {
		if creatureWorth(gs, p) > creatureWorth(gs, best) {
			best = p
		}
	}
	gameengine.DestroyPermanent(gs, best, src)
}
