package per_card

import (
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

func init() {
	registerCourtOfCunning(Global())
	AddResetHook(registerCourtOfCunning)
}

func registerCourtOfCunning(r *Registry) {
	const card = "Court of Cunning"
	r.OwnsETBTrigger(card)
	r.OnETB(card, func(gs *gameengine.GameState, court *gameengine.Permanent) {
		controller := court.Controller
		gameengine.QueuePerCardTrigger(gs, court, func(gs *gameengine.GameState, _ *gameengine.Permanent, _ map[string]interface{}) {
			gameengine.BecomeMonarch(gs, controller)
		}, nil)
	})
	r.OnTriggerCollector(card, "upkeep", func(gs *gameengine.GameState, court *gameengine.Permanent, _ map[string]interface{}) {
		if gs.Active == court.Controller && !court.PhasedOut && !gs.HasLostAllAbilities(court) {
			target := gameast.Filter{Base: "player", Targeted: true, Quantifier: "any"}
			gameengine.PushTriggeredAbility(gs, court, &gameast.Conditional{
				Condition: &gameast.Condition{Kind: "you_are_monarch"},
				Body:      &gameast.Mill{Count: *gameast.NumInt(10), Target: target},
				ElseBody:  &gameast.Mill{Count: *gameast.NumInt(2), Target: target},
			})
		}
	})
}
