package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerKotisSibsigChampion wires Kotis, Sibsig Champion:
//
//	Once during each of your turns, you may cast a creature spell from your
//	graveyard by exiling three other cards from your graveyard in addition to
//	paying its other costs.
//	Whenever one or more creatures you control enter, if one or more of them
//	entered from a graveyard or was cast from a graveyard, put two +1/+1
//	counters on Kotis.
//
// Not shared: 6 cards trigger on entering from a graveyard, each with
// another scope; the parser drops the event.
func registerKotisSibsigChampion(r *Registry) {
	r.OnTriggerCollector("Kotis, Sibsig Champion", "permanent_etb", func(gs *gameengine.GameState, p *gameengine.Permanent, ctx map[string]interface{}) {
		e, _ := ctx["perm"].(*gameengine.Permanent)
		from, _ := ctx["from_graveyard"].(bool)
		if e == nil || !from || !e.IsCreature() || e.Controller != p.Controller {
			return
		}
		gameengine.QueueGroupedPerCardTrigger(gs, p, "kotis", func(gs *gameengine.GameState, p *gameengine.Permanent, _ map[string]interface{}) {
			putCounters(gs, p, "+1/+1", 2)
		}, ctx)
	})
}
