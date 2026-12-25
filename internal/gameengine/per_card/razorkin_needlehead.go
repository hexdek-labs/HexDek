package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Razorkin Needlehead — {R}{R} Creature — Human Assassin 2/1.
//
//	This creature has first strike during your turn.
//	Whenever an opponent draws a card, this creature deals 1 damage to them.
//
// The prod AST carries "<per-card:razorkin_opp_draw_1_damage>" for the
// draw trigger, but no handler was ever registered, so the trigger never
// did anything (tape r4 g301: in play T21-T28 through many opponent draws,
// no damage). The condition is checked before the trigger is queued, so
// the controller's own draws put nothing on the stack. The first-strike
// half is still not modelled.

func init() {
	registerRazorkinNeedlehead(Global())
	AddResetHook(registerRazorkinNeedlehead)
}

func registerRazorkinNeedlehead(r *Registry) {
	r.OnTriggerCollector("Razorkin Needlehead", "card_drawn", razorkinCardDrawn)
}

func razorkinCardDrawn(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil || perm.Card == nil {
		return
	}
	drawer, ok := ctx["drawer_seat"].(int)
	if !ok || drawer == perm.Controller || drawer < 0 || drawer >= len(gs.Seats) ||
		perm.PhasedOut || gameengine.IsFaceDown(perm) || gs.HasLostAllAbilities(perm) {
		return
	}
	gameengine.QueuePerCardTrigger(gs, perm, func(gs *gameengine.GameState, source *gameengine.Permanent, _ map[string]interface{}) {
		if gameengine.SeatHasLeftGame(gs, drawer) || gs.Seats[drawer] == nil || gs.Seats[drawer].Lost {
			return
		}
		gameengine.DealDamage(gs, drawer, 1, source.Card.DisplayName())
		emit(gs, "razorkin_opp_draw_damage", source.Card.DisplayName(), map[string]interface{}{
			"seat":   source.Controller,
			"target": drawer,
		})
	}, nil)
}
