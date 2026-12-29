package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerConformerShuriken wires Conformer Shuriken:
//
//	Equipped creature has "Whenever this creature attacks, tap target creature
//	defending player controls. If that creature has greater power than this
//	creature, put a number of +1/+1 counters on this creature equal to the
//	difference."
//	Equip {2}
//
// Not shared: 2 cards compare power after tapping, with different triggers.
func registerConformerShuriken(r *Registry) {
	// The wearer has the ability, so its attack is not the Shuriken's own event.
	r.OnStateHook("Conformer Shuriken", "creature_attacks", func(gs *gameengine.GameState, p *gameengine.Permanent, ctx map[string]interface{}) {
		a, _ := ctx["attacker_perm"].(*gameengine.Permanent)
		if a == nil || a != p.AttachedTo {
			return
		}
		d, ok := gameengine.AttackerDefender(a)
		if !ok {
			return
		}
		if t := bestCreatureOf(gs, p.Controller, []int{d}, func(q *gameengine.Permanent) bool { return !q.Tapped }); t != nil {
			tapByEffect(gs, t, p.Card.DisplayName())
			putCounters(gs, a, "+1/+1", gs.PowerOf(t)-gs.PowerOf(a))
		}
	})
}
