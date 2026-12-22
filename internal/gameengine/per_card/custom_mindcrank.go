package per_card

import "github.com/hexdek/hexdek/internal/gameengine"

func init() {
	registerMindcrank(Global())
	AddResetHook(registerMindcrank)
}

func registerMindcrank(r *Registry) {
	r.OnTriggerCollector("Mindcrank", "life_change", mindcrankObserveLifeLoss)
}

func mindcrankObserveLifeLoss(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	seat, hasSeat := ctx["seat"].(int)
	delta, hasDelta := ctx["amount"].(int)
	if !hasSeat || !hasDelta || delta >= 0 || seat == perm.Controller ||
		perm.PhasedOut || gameengine.IsFaceDown(perm) || gs.HasLostAllAbilities(perm) {
		return
	}
	gameengine.PushPlayerMillTrigger(gs, perm, seat, -delta)
}
