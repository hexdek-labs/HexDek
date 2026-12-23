package per_card

import "github.com/hexdek/hexdek/internal/gameengine"

func init() {
	registerDreambornMuse(Global())
	AddResetHook(registerDreambornMuse)
}

func registerDreambornMuse(r *Registry) {
	r.OnTriggerCollector("Dreamborn Muse", "upkeep", collectDreambornMuseUpkeep)
}

func collectDreambornMuseUpkeep(gs *gameengine.GameState, muse *gameengine.Permanent, _ map[string]interface{}) {
	if muse.PhasedOut || gameengine.IsFaceDown(muse) || gs.HasLostAllAbilities(muse) {
		return
	}
	seat, controller := gs.Active, muse.Controller
	gameengine.QueuePerCardTrigger(gs, muse, func(gs *gameengine.GameState, source *gameengine.Permanent, _ map[string]interface{}) {
		if gameengine.SeatHasLeftGame(gs, seat) {
			return
		}
		snapshot := *source
		snapshot.Controller = controller
		gameengine.MillBatch(gs, []int{seat}, len(gs.Seats[seat].Hand), &snapshot)
	}, nil)
}
