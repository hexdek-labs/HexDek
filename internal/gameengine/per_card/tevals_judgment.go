package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerTevalsJudgment wires Teval's Judgment:
//
//	Whenever one or more cards leave your graveyard, choose one that hasn't
//	been chosen this turn —
//	• Draw a card.
//	• Create a Treasure token.
//	• Create a 2/2 black Zombie Druid creature token.
//
// Not shared: the only card whose modes can each be chosen once a turn on
// cards leaving the graveyard.
func registerTevalsJudgment(r *Registry) {
	r.OnTriggerCollector("Teval's Judgment", "graveyard_leave", func(gs *gameengine.GameState, p *gameengine.Permanent, ctx map[string]interface{}) {
		if ctx["seat"] == p.Controller {
			gameengine.QueueGroupedPerCardTrigger(gs, p, "tevals_judgment", tevalsJudgment, ctx)
		}
	})

}

func tevalsJudgment(gs *gameengine.GameState, p *gameengine.Permanent, _ map[string]interface{}) {
	for i, f := range []func(){
		func() { gameengine.DrawCards(gs, p.Controller, 1, p) },
		func() {
			mintTokens(gs, p.Controller, 1, p, false, func() *gameengine.Card {
				return &gameengine.Card{Name: "Zombie Druid", BasePower: 2, BaseToughness: 2, Colors: []string{"B"}, Types: []string{"token", "creature", "zombie", "druid"}}
			})
		},
		func() { gameengine.CreateTreasureToken(gs, p.Controller) },
	} {
		key := "judgment_mode_" + string(rune('a'+i))
		if p.Flags[key] != gs.Turn || gs.Turn == 0 {
			p.Flags[key] = gs.Turn
			f()
			return
		}
	}
}
