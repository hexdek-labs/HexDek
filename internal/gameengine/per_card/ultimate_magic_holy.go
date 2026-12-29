package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerUltimateMagicHoly wires Ultimate Magic: Holy:
//
//	Permanents you control gain indestructible until end of turn. If this
//	spell was cast from exile, prevent all damage that would be dealt to you
//	this turn.
//	Foretell {2}{W}
//
// Not shared: 5 cards make all permanents indestructible, this one with a
// second half for a cast from exile.
func registerUltimateMagicHoly(r *Registry) {
	r.OnResolve("Ultimate Magic: Holy", func(gs *gameengine.GameState, it *gameengine.StackItem) {
		for _, p := range gs.Seats[it.Controller].Battlefield {
			if p != nil {
				grantKeywordUntilEOT(gs, p, "indestructible")
			}
		}
		if it.CastZone == "exile" {
			gameengine.AddPreventionShield(gs, gameengine.PreventionShield{
				TargetSeat: it.Controller, Amount: -1, SourceCard: it.Card.DisplayName(), ExpiresEndOfTurn: true,
			})
		}
	})
	castUseful("Ultimate Magic: Holy", notOnItsOwn)
}
