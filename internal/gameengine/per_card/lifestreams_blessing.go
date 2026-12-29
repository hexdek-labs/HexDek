package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerLifestreamsBlessing wires Lifestream's Blessing:
//
//	Draw X cards, where X is the greatest power among creatures you controlled
//	as you cast this spell. If this spell was cast from exile, you gain twice
//	X life.
//	Foretell {4}{G}
//
// Not shared: 8 cards draw for the greatest power, this one with a second
// half for a cast from exile.
func registerLifestreamsBlessing(r *Registry) {
	r.OnResolve("Lifestream's Blessing", func(gs *gameengine.GameState, it *gameengine.StackItem) {
		x := greatestPowerOf(gs, it.Controller)
		gameengine.DrawCards(gs, it.Controller, x, spellAsSource(it))
		if it.CastZone == "exile" {
			gameengine.GainLife(gs, it.Controller, 2*x, it.Card.DisplayName())
		}
	})
	castUseful("Lifestream's Blessing", func(gs *gameengine.GameState, seat int, _ *gameengine.Card) bool {
		return greatestPowerOf(gs, seat) >= 3
	})
}

func greatestPowerOf(gs *gameengine.GameState, seat int) (n int) {
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.IsCreature() && !p.PhasedOut && gs.PowerOf(p) > n {
			n = gs.PowerOf(p)
		}
	}
	return
}
