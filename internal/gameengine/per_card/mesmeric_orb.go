package per_card

import "github.com/hexdek/hexdek/internal/gameengine"

func init() {
	registerMesmericOrb(Global())
	AddResetHook(registerMesmericOrb)
}

func registerMesmericOrb(r *Registry) {
	r.OnTriggerCollector("Mesmeric Orb", "permanent_untapped", collectMesmericOrbUntap)
}

func collectMesmericOrbUntap(gs *gameengine.GameState, orb *gameengine.Permanent, ctx map[string]interface{}) {
	if orb.PhasedOut || gs.HasLostAllAbilities(orb) {
		return
	}
	if duringUntapStep, _ := ctx["untap_step"].(bool); duringUntapStep {
		gameengine.QueuePerCardTriggerAfterUntap(gs, orb, resolveMesmericOrbUntap, ctx)
		return
	}
	gameengine.QueuePerCardTrigger(gs, orb, resolveMesmericOrbUntap, ctx)
}

func resolveMesmericOrbUntap(gs *gameengine.GameState, orb *gameengine.Permanent, ctx map[string]interface{}) {
	seat, ok := ctx["controller_seat"].(int)
	if ok {
		gameengine.MillBatch(gs, []int{seat}, 1, orb)
	}
}
