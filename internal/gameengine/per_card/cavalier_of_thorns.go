package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerCavalierOfThorns wires Cavalier of Thorns:
//
//	Reach
//	When this creature enters, reveal the top five cards of your library. Put
//	a land card from among them onto the battlefield and the rest into your
//	graveyard.
//	When this creature dies, you may exile it. If you do, put another target
//	card from your graveyard on top of your library.
//
// Not shared: the reveal is on 3 cards, each with another remainder; the
// death half is shared through exileSelfForGraveyardCard.
func registerCavalierOfThorns(r *Registry) {
	ownETB(r, "Cavalier of Thorns", cavalierOfThornsEnters)
	onDeath(r, "Cavalier of Thorns", func(gs *gameengine.GameState, p *gameengine.Permanent, _ map[string]interface{}) {
		exileSelfForGraveyardCard(gs, p, "library_top")
	})
}

func cavalierOfThornsEnters(gs *gameengine.GameState, p *gameengine.Permanent) {
	s := gs.Seats[p.Controller]
	n := 5
	if len(s.Library) < n {
		n = len(s.Library)
	}
	five := append([]*gameengine.Card(nil), s.Library[:n]...)
	var land *gameengine.Card
	for _, c := range five {
		if cardHasType(c, "land") && (land == nil || cardIsBasic(land) && !cardIsBasic(c)) {
			land = c
		}
	}
	for _, c := range five {
		if c != land {
			gameengine.MoveCard(gs, c, p.Controller, "library", "graveyard", "cavalier_of_thorns")
		}
	}
	if land != nil {
		enterBattlefieldWithETB(gs, p.Controller, land, false)
	}
}
