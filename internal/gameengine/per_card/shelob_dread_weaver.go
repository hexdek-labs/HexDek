package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerShelobDreadWeaver wires Shelob, Dread Weaver:
//
//	Whenever a nontoken creature an opponent controls dies, exile it.
//	{2}{B}, Put a creature card exiled with Shelob into its owner's graveyard:
//	Put two +1/+1 counters on Shelob. Draw a card.
//	{X}{1}{B}: Put target creature card with mana value X exiled with Shelob
//	onto the battlefield tapped under your control.
//
// Not shared: the abilities use the cards this permanent exiled; 3 cards
// exile dying creatures, none of them reuses them.
func registerShelobDreadWeaver(r *Registry) {
	r.OnTriggerIf("Shelob, Dread Weaver", "creature_dies", func(gs *gameengine.GameState, p *gameengine.Permanent, ctx map[string]interface{}) {
		c, _ := ctx["card"].(*gameengine.Card)
		if c == nil || !cardInZone(gs.Seats[c.Owner].Graveyard, c) {
			return
		}
		gameengine.MoveCard(gs, c, c.Owner, "graveyard", "exile", "shelob")
		if !cardInZone(p.ExiledWith, c) {
			p.ExiledWith = append(p.ExiledWith, c)
		}
	}, func(gs *gameengine.GameState, p *gameengine.Permanent, ctx map[string]interface{}) bool {
		d, _ := ctx["perm"].(*gameengine.Permanent)
		return d != nil && !d.IsToken() && d.Controller != p.Controller
	})
	shelobHas := func(gs *gameengine.GameState, p *gameengine.Permanent) bool { return shelobCard(gs, p, 99) != nil }
	onActivation(r, "Shelob, Dread Weaver", 1, shelobHas, func(gs *gameengine.GameState, p *gameengine.Permanent, _ map[string]interface{}) {
		// The cheapest card is spent as the cost.
		var low *gameengine.Card
		for _, c := range gameengine.CardsExiledWith(gs, p) {
			if cardHasType(c, "creature") && (low == nil || cardCMC(c) < cardCMC(low)) {
				low = c
			}
		}
		if low == nil {
			return
		}
		gameengine.MoveCard(gs, low, low.Owner, "exile", "graveyard", "shelob")
		putCounters(gs, p, "+1/+1", 2)
		gameengine.DrawCards(gs, p.Controller, 1, p)
	})
	onActivation(r, "Shelob, Dread Weaver", 3, shelobHas, func(gs *gameengine.GameState, p *gameengine.Permanent, ctx map[string]interface{}) {
		x, _ := ctx["x"].(int)
		if c := shelobCard(gs, p, x); c != nil {
			enterBattlefieldWithETB(gs, p.Controller, c, true)
		}
	})
}

func shelobCard(gs *gameengine.GameState, p *gameengine.Permanent, maxMV int) *gameengine.Card {
	return bestCardBy(gameengine.CardsExiledWith(gs, p), func(c *gameengine.Card) bool { return cardHasType(c, "creature") && cardCMC(c) <= maxMV })
}
