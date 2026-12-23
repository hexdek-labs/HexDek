package per_card

import "github.com/hexdek/hexdek/internal/gameengine"

func init() {
	registerPsychicCorrosion(Global())
	AddResetHook(registerPsychicCorrosion)
}

func registerPsychicCorrosion(r *Registry) {
	r.OnTriggerCollector("Psychic Corrosion", "card_drawn", psychicCorrosionCardDrawn)
}

func psychicCorrosionCardDrawn(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	drawer, ok := ctx["drawer_seat"].(int)
	if !ok || drawer != perm.Controller || perm.PhasedOut || gameengine.IsFaceDown(perm) ||
		gs.HasLostAllAbilities(perm) {
		return
	}
	gameengine.QueuePerCardTrigger(gs, perm, func(gs *gameengine.GameState, source *gameengine.Permanent, _ map[string]interface{}) {
		if gameengine.SeatHasLeftGame(gs, drawer) {
			return
		}
		millSource := source
		if source.Controller != drawer {
			snapshot := *source
			snapshot.Controller = drawer
			millSource = &snapshot
		}
		gameengine.MillBatch(gs, gs.Opponents(drawer), 2, millSource)
	}, nil)
}
