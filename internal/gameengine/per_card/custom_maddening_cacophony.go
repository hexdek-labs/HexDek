package per_card

import "github.com/hexdek/hexdek/internal/gameengine"

const maddeningCacophonyName = "Maddening Cacophony"

func init() {
	registerMaddeningCacophony(Global())
	AddResetHook(registerMaddeningCacophony)
}

func registerMaddeningCacophony(r *Registry) {
	r.OnResolve(maddeningCacophonyName, maddeningCacophonyResolve)
}

func maddeningCacophonyResolve(gs *gameengine.GameState, item *gameengine.StackItem) {
	source := &gameengine.Permanent{Card: item.Card, Controller: item.Controller}
	opponents := gs.Opponents(item.Controller)
	if kicked, _ := item.CostMeta["kicked"].(bool); kicked {
		gameengine.MillBatchBySeat(gs, opponents, func(seat int) int {
			return (len(gs.Seats[seat].Library) + 1) / 2
		}, source)
		return
	}
	gameengine.MillBatch(gs, opponents, 8, source)
}
