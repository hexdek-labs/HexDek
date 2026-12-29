package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerHeideggerShinraExecutive wires Heidegger, Shinra Executive:
//
//	At the beginning of combat on your turn, target creature you control gets
//	+X/+0 until end of turn, where X is the number of Soldiers you control.
//	At the beginning of your end step, create a number of 1/1 white Soldier
//	creature tokens equal to the number of opponents who control more
//	creatures than you.
//
// The attack bonus comes from the parsed trigger.
//
// Not shared: the only card that counts opponents with more creatures.
func registerHeideggerShinraExecutive(r *Registry) {
	creatures := func(gs *gameengine.GameState, seat int) (n int) {
		for _, q := range gs.Seats[seat].Battlefield {
			if q != nil && q.IsCreature() && !q.PhasedOut {
				n++
			}
		}
		return
	}
	r.OnTriggerIf("Heidegger, Shinra Executive", "end_step", func(gs *gameengine.GameState, p *gameengine.Permanent, _ map[string]interface{}) {
		n := 0
		for _, o := range gs.LivingOpponents(p.Controller) {
			if creatures(gs, o) > creatures(gs, p.Controller) {
				n++
			}
		}
		if n > 0 {
			mintTokens(gs, p.Controller, n, p, false, func() *gameengine.Card {
				return &gameengine.Card{Name: "Soldier", BasePower: 1, BaseToughness: 1, Colors: []string{"W"}, Types: []string{"token", "creature", "soldier"}}
			})
		}
	}, isOwnTurn)
}
