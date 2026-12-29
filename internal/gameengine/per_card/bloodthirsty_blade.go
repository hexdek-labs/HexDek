package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerBloodthirstyBlade wires Bloodthirsty Blade:
//
//	Equipped creature gets +2/+0 and is goaded.
//	{1}: Attach this Equipment to target creature an opponent controls.
//	Activate only as a sorcery.
//
// Not shared: the only Equipment that attaches to an opponent's creature and
// goads it.
func registerBloodthirstyBlade(r *Registry) {
	onActivation(r, "Bloodthirsty Blade", 1, func(gs *gameengine.GameState, p *gameengine.Permanent) bool {
		return p.AttachedTo == nil && bestCreatureOf(gs, p.Controller, gs.LivingOpponents(p.Controller), nil) != nil
	}, func(gs *gameengine.GameState, p *gameengine.Permanent, _ map[string]interface{}) {
		if t := bestCreatureOf(gs, p.Controller, gs.LivingOpponents(p.Controller), nil); t != nil {
			attachEquipment(gs, p, t)
			gameengine.GoadCreature(gs, p.Controller, t)
		}
	})
	// "Equipped creature is goaded" holds as long as the Blade is attached.
	r.OnStateHook("Bloodthirsty Blade", "upkeep_controller", func(gs *gameengine.GameState, p *gameengine.Permanent, _ map[string]interface{}) {
		if p.AttachedTo != nil && p.AttachedTo.Controller != p.Controller {
			gameengine.GoadCreature(gs, p.Controller, p.AttachedTo)
		}
	})
}
