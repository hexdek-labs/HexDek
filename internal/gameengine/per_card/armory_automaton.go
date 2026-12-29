package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerArmoryAutomaton wires Armory Automaton:
//
//	Whenever this creature enters or attacks, you may attach any number of
//	target Equipment to it.
//
// Not shared: 3 cards attach any number of Equipment, each to something
// else.
func registerArmoryAutomaton(r *Registry) {
	equipAll := func(gs *gameengine.GameState, p *gameengine.Permanent, stealAttached bool) {
		for _, s := range gs.Seats {
			for _, q := range s.Battlefield {
				if q != nil && q.IsEquipment() && !q.PhasedOut && (q.AttachedTo == nil || stealAttached && q.AttachedTo.Controller != p.Controller) {
					attachEquipment(gs, q, p)
				}
			}
		}
	}
	ownETB(r, "Armory Automaton", func(gs *gameengine.GameState, p *gameengine.Permanent) { equipAll(gs, p, true) })
	r.OnTriggerIf("Armory Automaton", "creature_attacks", func(gs *gameengine.GameState, p *gameengine.Permanent, _ map[string]interface{}) {
		equipAll(gs, p, true)
	},
		func(_ *gameengine.GameState, p *gameengine.Permanent, ctx map[string]interface{}) bool {
			return ctx["attacker_perm"] == p
		})
}
