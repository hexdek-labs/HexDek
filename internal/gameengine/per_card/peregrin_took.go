package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Peregrin Took — {2}{G}, Legendary Creature — Halfling Citizen, 2/3.
//
//	If one or more tokens would be created under your control, those tokens
//	plus an additional Food token are created instead.
//	Sacrifice three Foods: Draw a card.
//
// The token clause exports as a replacement_static node nothing reads (tape
// r5 g401/g405: Nuka-Cola Foods, Treasures and Gimbal's Gremlins all arrived
// without the extra Food). Like Stridehangar Automaton it runs as a state
// hook on token_created, so the Food is made with the tokens and nothing
// goes on the stack. "One or more tokens" means one Food per creation
// event, not one per token: the hook acts once per gs.TokenEventSeq (bumped
// once per would_create_token event). token_created's re-entrancy guard
// keeps the Food itself from feeding back into this.
func init() {
	registerPeregrinTook(Global())
	AddResetHook(registerPeregrinTook)
}

func registerPeregrinTook(r *Registry) {
	r.OnStateHook("Peregrin Took", "token_created", peregrinExtraFood)
}

const peregrinSeqFlag = "peregrin_food_event_seq"

func peregrinExtraFood(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil || perm.Card == nil || ctx == nil {
		return
	}
	// A token made by this event can't replace its own creation (a token
	// copy of this card; tape r16 g1504).
	if gameengine.TokenCreatedByCurrentEvent(gs, perm) {
		return
	}
	if seat, ok := ctx["controller_seat"].(int); !ok || seat != perm.Controller {
		return
	}
	if n, _ := ctx["count"].(int); n <= 0 {
		return
	}
	if perm.Flags == nil {
		perm.Flags = map[string]int{}
	}
	// TokenEventSeq is >= 1 once any event has fired; store seq+1 so the
	// zero value means "never".
	if gs.TokenEventSeq > 0 && perm.Flags[peregrinSeqFlag] == gs.TokenEventSeq+1 {
		return
	}
	perm.Flags[peregrinSeqFlag] = gs.TokenEventSeq + 1
	gameengine.CreateFoodToken(gs, perm.Controller)
	emit(gs, "peregrin_took_extra_food", perm.Card.DisplayName(), map[string]interface{}{
		"seat": perm.Controller,
	})
}
