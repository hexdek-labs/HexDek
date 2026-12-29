package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerGrishnakhBrashInstigator wires Grishnákh, Brash Instigator:
//
//	When Grishnákh enters, amass Orcs 2. When you do, until end of turn, gain
//	control of target nonlegendary creature an opponent controls with power
//	less than or equal to the amassed Army's power. Untap that creature. It
//	gains haste until end of turn.
//
// Not shared: the only card that steals a creature by the Army's power.
func registerGrishnakhBrashInstigator(r *Registry) {
	ownETB(r, "Grishnákh, Brash Instigator", func(gs *gameengine.GameState, p *gameengine.Permanent) {
		army := gameengine.Amass(gs, p.Controller, 2, "orc")
		if army == nil {
			return
		}
		takeControl(gs, bestCreatureOf(gs, p.Controller, gs.LivingOpponents(p.Controller), func(q *gameengine.Permanent) bool {
			return !q.IsLegendary() && gs.PowerOf(q) <= gs.PowerOf(army)
		}), p.Controller, nil)
	})
}
