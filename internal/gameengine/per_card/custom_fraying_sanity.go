package per_card

import "github.com/hexdek/hexdek/internal/gameengine"

func init() {
	registerFrayingSanity(Global())
	AddResetHook(registerFrayingSanity)
}

func registerFrayingSanity(r *Registry) {
	r.OnTriggerCollector("Fraying Sanity", "end_step", frayingSanityEndStep)
}

func frayingSanityEndStep(gs *gameengine.GameState, aura *gameengine.Permanent, _ map[string]interface{}) {
	enchanted, attached := gameengine.EnchantedPlayer(gs, aura)
	if aura.PhasedOut || gs.HasLostAllAbilities(aura) || !attached {
		return
	}
	gameengine.QueuePerCardTrigger(gs, aura, func(gs *gameengine.GameState, source *gameengine.Permanent, _ map[string]interface{}) {
		if !gameengine.SeatHasLeftGame(gs, enchanted) {
			gameengine.MillBatch(gs, []int{enchanted}, gs.Seats[enchanted].Turn.CardsEnteredGraveyard, source)
		}
	}, nil)
}
