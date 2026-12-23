package per_card

import "github.com/hexdek/hexdek/internal/gameengine"

func init() {
	registerDannyPink(Global())
	AddResetHook(registerDannyPink)
}

func registerDannyPink(r *Registry) {
	r.OnTriggerCollector("Danny Pink", "counter_placed", dannyPinkCounterPlaced)
}

func dannyPinkCounterPlaced(gs *gameengine.GameState, danny *gameengine.Permanent, ctx map[string]interface{}) {
	if danny.PhasedOut || gameengine.IsFaceDown(danny) || gs.HasLostAllAbilities(danny) {
		return
	}
	target, _ := ctx["target_perm"].(*gameengine.Permanent)
	first, _ := ctx["first_counter_placement_this_turn"].(bool)
	controller := danny.Controller
	if !first || target == nil || target.PhasedOut || target.Controller != controller ||
		!gs.IsCreatureOf(target) || gs.HasLostAllAbilities(target) {
		return
	}

	// The creature has the granted ability. It draws for the controller
	// who controlled that ability when it triggered.
	gameengine.QueuePerCardTrigger(gs, target, func(gs *gameengine.GameState, source *gameengine.Permanent, _ map[string]interface{}) {
		if !gameengine.SeatHasLeftGame(gs, controller) {
			gameengine.DrawN(gs, controller, 1, source)
		}
	}, nil)
}
