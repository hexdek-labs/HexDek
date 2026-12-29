package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerBrashTaunter wires Brash Taunter:
//
//	Indestructible
//	Whenever this creature is dealt damage, it deals that much damage to
//	target opponent.
//	{2}{R}, {T}: This creature fights another target creature.
//
// Not shared: 4 cards fight as an ability; the parser keeps the sentence as
// untyped text and each comes with other targets.
func registerBrashTaunter(r *Registry) {
	tauntTarget := func(gs *gameengine.GameState, p *gameengine.Permanent) *gameengine.Permanent {
		return bestCreatureOf(gs, p.Controller, gs.LivingOpponents(p.Controller), func(q *gameengine.Permanent) bool { return gs.PowerOf(q) >= 2 })
	}
	onActivation(r, "Brash Taunter", 2, func(gs *gameengine.GameState, p *gameengine.Permanent) bool { return tauntTarget(gs, p) != nil }, func(gs *gameengine.GameState, p *gameengine.Permanent, _ map[string]interface{}) {
		if t := tauntTarget(gs, p); t != nil {
			gameengine.FightPermanents(gs, p, t, p)
		}
	})
}
