package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerSarumanTheWhiteHand wires Saruman, the White Hand:
//
//	Whenever you cast a noncreature spell, amass Orcs X, where X is that
//	spell's mana value.
//	Goblins and Orcs you control have ward {2}.
//
// The ward uses the engine's ward for a group of permanents.
//
// Not shared: 9 cards amass X, each counting something else.
func registerSarumanTheWhiteHand(r *Registry) {
	r.OnTriggerIf("Saruman, the White Hand", "noncreature_spell_cast", func(gs *gameengine.GameState, p *gameengine.Permanent, ctx map[string]interface{}) {
		c, _ := ctx["card"].(*gameengine.Card)
		if n := cardCMC(c); n > 0 {
			gameengine.Amass(gs, p.Controller, n, "orc")
		}
	}, func(_ *gameengine.GameState, p *gameengine.Permanent, ctx map[string]interface{}) bool {
		return ctx["caster_seat"] == p.Controller
	})
	r.OnETB("Saruman, the White Hand", func(gs *gameengine.GameState, p *gameengine.Permanent) {
		gameengine.AddSeatWardCost(gs, p, gameengine.WardCost{Type: gameengine.WardCostMana, Amount: 2}, func(q *gameengine.Permanent) bool {
			return q != nil && q.Controller == p.Controller && (hasCreatureType(gs, q, "goblin") || hasCreatureType(gs, q, "orc"))
		})
	})
}
