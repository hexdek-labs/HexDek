package per_card

import (
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

func registerKetramoseTheNewDawn(r *Registry) {
	r.OnTriggerCollector("Ketramose, the New Dawn", "cards_exiled_from_graveyards_or_battlefield", ketramoseCardsExiled)
}

func ketramoseCardsExiled(gs *gameengine.GameState, perm *gameengine.Permanent, _ map[string]interface{}) {
	if gs.Active != perm.Controller || perm.PhasedOut || gameengine.IsFaceDown(perm) || gs.HasLostAllAbilities(perm) {
		return
	}
	controller := gameast.Filter{Base: "controller"}
	gameengine.PushTriggeredAbility(gs, perm, &gameast.Sequence{Items: []gameast.Effect{
		&gameast.Draw{Count: *gameast.NumInt(1), Target: controller},
		&gameast.LoseLife{Amount: *gameast.NumInt(1), Target: controller},
	}})
}
