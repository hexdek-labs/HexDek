package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerConduitOfWorlds wires Conduit of Worlds:
//
//	You may play lands from your graveyard.
//	{T}: Choose target nonland permanent card in your graveyard. If you
//	haven't cast a spell this turn, you may cast that card. If you do, you
//	can't cast additional spells this turn. Activate only as a sorcery.
//
// Not shared: the only card that casts a permanent card from the graveyard
// as an ability and then stops further casting.
func registerConduitOfWorlds(r *Registry) {
	onActivation(r, "Conduit of Worlds", 1, func(gs *gameengine.GameState, p *gameengine.Permanent) bool {
		return conduitCard(gs, p.Controller) != nil
	}, func(gs *gameengine.GameState, p *gameengine.Permanent, _ map[string]interface{}) {
		c := conduitCard(gs, p.Controller)
		if c == nil {
			return
		}
		g := gameengine.NewFreeCastFromExilePermission(p.Controller, p.Card.DisplayName())
		g.Zone, g.ManaCost = "graveyard", -1
		gameengine.RegisterZoneCastGrant(gs, c, g)
		if _, err := gameengine.CastFromZone(gs, p.Controller, c, "graveyard", g, nil); err != nil {
			gameengine.RemoveZoneCastGrant(gs, c)
		}
	})
}

// conduitCard is the best nonland permanent card in seat's graveyard it can
// pay for, if the seat has cast nothing this turn.
func conduitCard(gs *gameengine.GameState, seat int) *gameengine.Card {
	s := gs.Seats[seat]
	if s.Turn.SpellsCast > 0 {
		return nil
	}
	pool := gameengine.EnsureTypedPool(s)
	return bestCardBy(s.Graveyard, func(c *gameengine.Card) bool {
		return isPermanentCard(c) && !cardHasType(c, "land") && gameengine.CalculateTotalCost(gs, c, seat) <= pool.Total() &&
			gameengine.CanSupplyColoredPips(pool, c)
	})
}
