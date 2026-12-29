package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerRisenReef wires Risen Reef:
//
//	Whenever this creature or another Elemental you control enters, look at
//	the top card of your library. If it's a land card, you may put it onto the
//	battlefield tapped. If you don't put the card onto the battlefield, put it
//	into your hand.
//
// Not shared: 11 cards look at the top card for a land, each with its own
// trigger and leftovers.
func registerRisenReef(r *Registry) {
	r.OnTriggerIf("Risen Reef", "permanent_etb", risenReef, func(gs *gameengine.GameState, p *gameengine.Permanent, ctx map[string]interface{}) bool {
		e, _ := ctx["perm"].(*gameengine.Permanent)
		return e == p || e != nil && e.Controller == p.Controller && hasCreatureType(gs, e, "elemental")
	})
}

func risenReef(gs *gameengine.GameState, p *gameengine.Permanent, _ map[string]interface{}) {
	s := gs.Seats[p.Controller]
	if len(s.Library) == 0 {
		return
	}
	top := s.Library[0]
	if cardHasType(top, "land") {
		enterBattlefieldWithETB(gs, p.Controller, top, true)
		return
	}
	gameengine.MoveCard(gs, top, p.Controller, "library", "hand", "risen_reef")
}
