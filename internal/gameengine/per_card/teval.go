package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerTeval wires Teval, the Balanced Scale:
//
//	Flying
//	Whenever Teval attacks, mill three cards. Then you may return a land card
//	from your graveyard to the battlefield tapped.
//	Whenever one or more cards leave your graveyard, create a 2/2 black
//	Zombie Druid creature token.
//
// The Zombie Druid comes from the engine (leave_graveyard_triggers.go). This
// file used to describe and play another card.
//
// Not shared: the only card with this mill and return in one sentence.
func registerTeval(r *Registry) {
	r.OnTriggerIf("Teval, the Balanced Scale", "creature_attacks", func(gs *gameengine.GameState, p *gameengine.Permanent, _ map[string]interface{}) {
		gameengine.MillBatch(gs, []int{p.Controller}, 3, p)
		var land *gameengine.Card
		for _, c := range gs.Seats[p.Controller].Graveyard {
			if cardHasType(c, "land") && (land == nil || cardIsBasic(land) && !cardIsBasic(c)) {
				land = c
			}
		}
		if land != nil {
			gameengine.MoveCard(gs, land, p.Controller, "graveyard", "battlefield_tapped", "teval")
		}
	}, func(_ *gameengine.GameState, p *gameengine.Permanent, ctx map[string]interface{}) bool {
		return ctx["attacker_perm"] == p
	})
}
