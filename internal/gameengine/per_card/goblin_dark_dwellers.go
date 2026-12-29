package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerGoblinDarkDwellers wires Goblin Dark-Dwellers:
//
//	Menace
//	When this creature enters, you may cast target instant or sorcery card
//	with mana value 3 or less from your graveyard without paying its mana
//	cost. If that spell would be put into your graveyard, exile it instead.
//
// Not shared: 7 cards cast a spell from a graveyard as they enter, with
// different zones and limits; only castBestForFree is common.
func registerGoblinDarkDwellers(r *Registry) {
	ownETB(r, "Goblin Dark-Dwellers", func(gs *gameengine.GameState, p *gameengine.Permanent) {
		castBestForFree(gs, p.Controller, gs.Seats[p.Controller].Graveyard, "graveyard", "Goblin Dark-Dwellers", true,
			func(c *gameengine.Card) bool { return isInstantOrSorcery(c) && cardCMC(c) <= 3 })
	})
}
