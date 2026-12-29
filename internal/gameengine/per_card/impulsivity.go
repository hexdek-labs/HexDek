package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerImpulsivity wires Impulsivity:
//
//	When this creature enters, you may cast target instant or sorcery card
//	from a graveyard without paying its mana cost. If that spell would be put
//	into a graveyard, exile it instead.
//	Encore {7}{R}{R}
//
// Not shared: 7 cards cast a spell from a graveyard as they enter, with
// different zones and limits; only castBestForFree is common.
func registerImpulsivity(r *Registry) {
	ownETB(r, "Impulsivity", func(gs *gameengine.GameState, p *gameengine.Permanent) {
		castBestForFree(gs, p.Controller, allGraveyardCards(gs), "graveyard", "Impulsivity", true, isInstantOrSorcery)
	})
}
