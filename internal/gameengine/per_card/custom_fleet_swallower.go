package per_card

import (
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

func init() {
	registerFleetSwallower(Global())
	AddResetHook(registerFleetSwallower)
}

func registerFleetSwallower(r *Registry) {
	r.OnTriggerCollector("Fleet Swallower", "creature_attacks", collectFleetSwallowerAttack)
}

func collectFleetSwallowerAttack(gs *gameengine.GameState, source *gameengine.Permanent, ctx map[string]interface{}) {
	attacker, _ := ctx["attacker_perm"].(*gameengine.Permanent)
	if attacker != source || source.PhasedOut || gameengine.IsFaceDown(source) || gs.HasLostAllAbilities(source) {
		return
	}
	gameengine.PushTriggeredAbility(gs, source, &gameast.Mill{
		Count: *gameast.NumStr(gameengine.HalfTargetLibraryRoundedUp),
		Target: gameast.Filter{Base: "player", Targeted: true},
	})
}
