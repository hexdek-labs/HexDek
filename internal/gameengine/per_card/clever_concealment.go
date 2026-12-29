package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerCleverConcealment wires Clever Concealment:
//
//	Convoke
//	Any number of target nonland permanents you control phase out.
//
// Not shared: the only card that phases out any number of its caster's
// permanents.
func registerCleverConcealment(r *Registry) {
	r.OnResolve("Clever Concealment", func(gs *gameengine.GameState, it *gameengine.StackItem) {
		for _, p := range append([]*gameengine.Permanent(nil), gs.Seats[it.Controller].Battlefield...) {
			if p != nil && !p.IsLand() && !p.PhasedOut {
				gameengine.PhaseOut(gs, p)
			}
		}
	})
	castUseful("Clever Concealment", notOnItsOwn)
}
