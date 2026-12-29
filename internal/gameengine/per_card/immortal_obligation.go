package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerImmortalObligation wires Immortal Obligation:
//
//	Return target creature card from an opponent's graveyard to the
//	battlefield under their control with a duty counter on it. For as long as
//	that creature has a duty counter on it, it is goaded, can't attack you or
//	a permanent you control, and can't block creatures you control.
//
// Not shared: the only card that returns a creature under its owner's
// control with a duty counter.
func registerImmortalObligation(r *Registry) {
	r.OnResolve("Immortal Obligation", func(gs *gameengine.GameState, it *gameengine.StackItem) {
		c := bestDeadCreature(gs, gs.LivingOpponents(it.Controller))
		if c == nil {
			return
		}
		for _, p := range gameengine.ReturnGraveyardCardsUnderControl(gs, c.Owner, []*gameengine.Card{c}, "immortal_obligation") {
			p.AddCounter("duty", 1)
			gameengine.GoadIndefinitely(gs, it.Controller, p)
			p.Flags[gameengine.CantAttackSeatFlag(it.Controller)] = 1
			p.Flags[gameengine.CantBlockSeatFlag(it.Controller)] = 1
		}
	})
	castUseful("Immortal Obligation", func(gs *gameengine.GameState, seat int, _ *gameengine.Card) bool {
		// Someone else must be left for the creature to attack.
		opps := gs.LivingOpponents(seat)
		return len(opps) >= 2 && bestDeadCreature(gs, opps) != nil
	})
}
