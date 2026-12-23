package per_card

import "github.com/hexdek/hexdek/internal/gameengine"

func init() {
	registerIncreasingConfusion(Global())
	AddResetHook(registerIncreasingConfusion)
}

func registerIncreasingConfusion(r *Registry) {
	r.OnResolve("Increasing Confusion", increasingConfusionResolve)
}

func increasingConfusionResolve(gs *gameengine.GameState, item *gameengine.StackItem) {
	if len(item.Targets) != 1 || item.Targets[0].Kind != gameengine.TargetKindSeat || item.ChosenX <= 0 {
		return
	}
	count := item.ChosenX
	if item.CastZone == gameengine.ZoneGraveyard {
		count *= 2
	}
	source := &gameengine.Permanent{Card: item.Card, Controller: item.Controller, Owner: item.Card.Owner}
	gameengine.MillBatch(gs, []int{item.Targets[0].Seat}, count, source)
}
