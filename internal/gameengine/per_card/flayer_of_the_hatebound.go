package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerFlayerOfTheHatebound wires Flayer of the Hatebound:
//
//	Undying
//	Whenever this creature or another creature enters from your graveyard,
//	that creature deals damage equal to its power to any target.
//
// Not shared: the only card that deals damage for creatures returning from
// the graveyard.
func registerFlayerOfTheHatebound(r *Registry) {
	r.OnTriggerIf("Flayer of the Hatebound", "permanent_etb", func(gs *gameengine.GameState, p *gameengine.Permanent, ctx map[string]interface{}) {
		e, _ := ctx["perm"].(*gameengine.Permanent)
		n := gs.PowerOf(e)
		if t := bestCreatureOf(gs, p.Controller, gs.LivingOpponents(p.Controller), func(q *gameengine.Permanent) bool {
			return gs.ToughnessOf(q)-q.MarkedDamage <= n && gs.PowerOf(q) >= 4 && !gs.HasKeywordOf(q, "indestructible")
		}); t != nil {
			gameengine.DealDamageByPermanent(gs, e, t, n)
		} else if o := highestLifeOpponent(gs, p.Controller); o >= 0 {
			damagePlayer(gs, o, n, e.Card.DisplayName())
		}
	}, func(gs *gameengine.GameState, p *gameengine.Permanent, ctx map[string]interface{}) bool {
		e, _ := ctx["perm"].(*gameengine.Permanent)
		from, _ := ctx["from_graveyard"].(bool)
		return e != nil && from && e.IsCreature() && e.Owner == p.Controller
	})
}
