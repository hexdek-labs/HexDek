package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

func init() {
	registerFathomMage(Global())
	AddResetHook(registerFathomMage)
}

func registerFathomMage(r *Registry) {
	// Evolve is handled by the engine's keyword path.
	r.OnTriggerCollector("Fathom Mage", "counter_placed", fathomMageCounterPlaced)
}

func fathomMageCounterPlaced(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	target, _ := ctx["target_perm"].(*gameengine.Permanent)
	kind, _ := ctx["counter_kind"].(string)
	count, _ := ctx["amount"].(int)
	if target != perm || kind != "+1/+1" || perm.PhasedOut || gameengine.IsFaceDown(perm) ||
		gs.HasLostAllAbilities(perm) {
		return
	}

	// The event reports the post-replacement count. Fathom Mage triggers
	// once for each counter, including counters placed simultaneously.
	controller := perm.Controller
	draw := func(gs *gameengine.GameState, source *gameengine.Permanent, _ map[string]interface{}) {
		if gameengine.SeatHasLeftGame(gs, controller) {
			return
		}
		if len(gs.Seats[controller].Library) == 0 {
			return
		}
		if !gameengine.OfferOptionalAction(gs, controller, gameengine.OptionalActionOffer{Source: source.Card.DisplayName(), Kind: "draw"}) {
			return
		}
		gameengine.DrawN(gs, controller, 1, source)
	}
	for range count {
		gameengine.QueuePerCardTrigger(gs, perm, draw, nil)
	}
}
