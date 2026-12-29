package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerStragoAndRelm wires Strago and Relm:
//
//	Sketch and Lore — {2}{R}, {T}: Target opponent exiles cards from the top
//	of their library until they exile an instant, sorcery, or creature card.
//	You may cast that card without paying its mana cost. If you cast a
//	creature spell this way, it gains haste and "At the beginning of the end
//	step, sacrifice this creature." Activate only as a sorcery.
//
// Not shared: 31 cards exile until they find something, each with another
// stop and use; this one also has a tiered cost.
func registerStragoAndRelm(r *Registry) {
	onActivation(r, "Strago and Relm", 0, func(gs *gameengine.GameState, p *gameengine.Permanent) bool {
		pool := gameengine.EnsureTypedPool(gs.Seats[p.Controller])
		return pool.Total() >= 3 && gameengine.CanSupplyColoredPipsForCost(pool, "{2}{R}")
	}, stragoAndRelm)
}

func stragoAndRelm(gs *gameengine.GameState, p *gameengine.Permanent, _ map[string]interface{}) {
	o := biggestOpponent(gs, p.Controller)
	if o < 0 || !gameengine.PayGenericCost(gs, gs.Seats[p.Controller], 3, "", "activated_ability", p.Card.DisplayName()) {
		return
	}
	for len(gs.Seats[o].Library) > 0 {
		c := gs.Seats[o].Library[0]
		gameengine.MoveCard(gs, c, o, "library", "exile", "strago_and_relm")
		if !isInstantOrSorcery(c) && !cardHasType(c, "creature") {
			continue
		}
		if castForFree(gs, p.Controller, c, "exile", "Strago and Relm", false) && cardHasType(c, "creature") {
			for _, q := range gs.Seats[p.Controller].Battlefield {
				if q != nil && q.Card == c {
					grantKeywordUntilEOT(gs, q, "haste")
					sacrificeAtNextEndStep(gs, q, "Strago and Relm")
				}
			}
		}
		return
	}
}
