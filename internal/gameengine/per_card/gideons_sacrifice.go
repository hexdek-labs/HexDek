package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerGideonsSacrifice wires Gideon's Sacrifice:
//
//	Choose a creature or planeswalker you control. All damage that would be
//	dealt this turn to you and permanents you control is dealt to the chosen
//	permanent instead.
//
// Not shared: 2 other cards redirect damage to one creature, for other
// players and times.
func registerGideonsSacrifice(r *Registry) {
	r.OnResolve("Gideon's Sacrifice", gideonsSacrifice)

}

// gideonsSacrifice sends all damage to its controller and their permanents
// this turn to one creature: an indestructible one if there is one.
func gideonsSacrifice(gs *gameengine.GameState, it *gameengine.StackItem) {
	var chosen *gameengine.Permanent
	score := func(p *gameengine.Permanent) int {
		n := gs.ToughnessOf(p)
		if gs.HasKeywordOf(p, "indestructible") {
			n += 1000
		}
		if p.Card.DisplayName() == "Brash Taunter" || p.Card.DisplayName() == "Boros Reckoner" {
			n += 500
		}
		return n
	}
	seat := it.Controller
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.IsCreature() && !p.PhasedOut && (chosen == nil || score(p) > score(chosen)) {
			chosen = p
		}
	}
	if chosen == nil {
		return
	}
	const handler = "gideons_sacrifice"
	busy := false
	gs.RegisterDamageReplacement(&gameengine.DamageReplacement{HandlerID: handler, Fn: func(gs *gameengine.GameState, ctx *gameengine.DamageContext) {
		if busy || ctx.Amount <= 0 || ctx.TargetSeat != seat || ctx.TargetPerm == chosen || !gameengine.IsEffectivelyOnBattlefield(gs, chosen) {
			return
		}
		n := ctx.Amount
		ctx.Prevented, ctx.Amount = true, 0
		src := ctx.Source
		if src == nil {
			src = &gameengine.Permanent{Card: &gameengine.Card{Name: ctx.SourceName}, Controller: gs.Active, Owner: gs.Active, Flags: map[string]int{}}
		}
		busy = true
		gameengine.DealDamageByPermanent(gs, src, chosen, n)
		busy = false
	}})
	gs.RegisterDelayedTrigger(&gameengine.DelayedTrigger{
		TriggerAt: "end_of_turn", ControllerSeat: seat, SourceCardName: it.Card.DisplayName(), OneShot: true,
		EffectFn: func(gs *gameengine.GameState) { removeDamageReplacementByHandler(gs, handler) },
	})
}
