package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerPrisonersDilemma wires Prisoner's Dilemma:
//
//	Each opponent secretly chooses silence or snitch, then the choices are
//	revealed. If each opponent chose silence, Prisoner's Dilemma deals 4
//	damage to each of them. If each opponent chose snitch, Prisoner's Dilemma
//	deals 8 damage to each of them. Otherwise, Prisoner's Dilemma deals 12
//	damage to each opponent who chose silence.
//	Flashback {5}{R}{R}
//
// Not shared: the only card with this choice.
func registerPrisonersDilemma(r *Registry) {
	r.OnResolve("Prisoner's Dilemma", func(gs *gameengine.GameState, it *gameengine.StackItem) {
		opps := gs.LivingOpponents(it.Controller)
		var silent, snitch []int
		for _, o := range opps {
			if rngIntn(gs, 2) == 0 {
				silent = append(silent, o)
			} else {
				snitch = append(snitch, o)
			}
		}
		who, n := silent, 12
		if len(snitch) == 0 {
			n = 4
		} else if len(silent) == 0 {
			who, n = snitch, 8
		}
		for _, o := range who {
			damagePlayer(gs, o, n, it.Card.DisplayName())
		}
	})
}
