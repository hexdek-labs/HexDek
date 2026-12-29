package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerRiverKelpie wires River Kelpie:
//
//	Whenever this creature or another permanent enters from a graveyard, draw
//	a card.
//	Whenever a player casts a spell from a graveyard, draw a card.
//	Persist
//
// Not shared: the only card that draws both for permanents entering and for
// spells cast from a graveyard.
func registerRiverKelpie(r *Registry) {
	draw1 := func(gs *gameengine.GameState, p *gameengine.Permanent, _ map[string]interface{}) {
		gameengine.DrawCards(gs, p.Controller, 1, p)
	}
	r.OnTriggerIf("River Kelpie", "permanent_etb", draw1, func(gs *gameengine.GameState, p *gameengine.Permanent, ctx map[string]interface{}) bool {
		// A permanent spell cast from a graveyard enters from the stack.
		e, _ := ctx["perm"].(*gameengine.Permanent)
		return gameengine.EnteredFromGraveyard(e)
	})
	r.OnTriggerIf("River Kelpie", "spell_cast", draw1, func(gs *gameengine.GameState, p *gameengine.Permanent, ctx map[string]interface{}) bool {
		return ctx["cast_zone"] == "graveyard"
	})
}
