package per_card

import (
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

func init() {
	registerSphinxTutelage(Global())
	AddResetHook(registerSphinxTutelage)
}

func registerSphinxTutelage(r *Registry) {
	r.OnTriggerCollector("Sphinx's Tutelage", "card_drawn", collectSphinxTutelageDraw)
}

func collectSphinxTutelageDraw(gs *gameengine.GameState, source *gameengine.Permanent, ctx map[string]interface{}) {
	drawer, ok := ctx["drawer_seat"].(int)
	if !ok || drawer != source.Controller || source.PhasedOut ||
		gameengine.IsFaceDown(source) || gs.HasLostAllAbilities(source) {
		return
	}
	gameengine.PushTriggeredAbility(gs, source, &gameast.Mill{
		Count: *gameast.NumStr(gameengine.RepeatMillTwoOnSharedNonlandColor),
		Target: gameast.Filter{Base: "opponent", Targeted: true},
	})
}
