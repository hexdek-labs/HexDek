package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerYuffieMateriaHunter wires Yuffie, Materia Hunter:
//
//	Ninjutsu {1}{R}
//	When Yuffie enters, gain control of target noncreature artifact for as
//	long as you control Yuffie. Then you may attach an Equipment you control
//	to Yuffie.
//
// Not shared: 3 cards take an artifact while they stay; this one attaches an
// Equipment as well and may not take a creature.
func registerYuffieMateriaHunter(r *Registry) {
	ownETB(r, "Yuffie, Materia Hunter", func(gs *gameengine.GameState, p *gameengine.Permanent) {
		var best *gameengine.Permanent
		for _, o := range gs.LivingOpponents(p.Controller) {
			for _, q := range gs.Seats[o].Battlefield {
				if q != nil && gs.HasTypeOf(q, "artifact") && !q.IsCreature() && canBeTargetedBy(gs, q, p.Controller) &&
					(best == nil || cardCMC(q.Card) > cardCMC(best.Card)) {
					best = q
				}
			}
		}
		takeControl(gs, best, p.Controller, p)
		for _, q := range gs.Seats[p.Controller].Battlefield {
			if q != nil && q.IsEquipment() && q.AttachedTo == nil {
				attachEquipment(gs, q, p)
				break
			}
		}
	})
}
