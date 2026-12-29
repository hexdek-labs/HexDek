package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerTreasonOfIsengard wires Treason of Isengard:
//
//	Put up to one target instant or sorcery card from your graveyard on top of
//	your library.
//	Amass Orcs 2.
//
// Not shared: the only card that puts a spell back on top and amasses.
func registerTreasonOfIsengard(r *Registry) {
	r.OnResolve("Treason of Isengard", func(gs *gameengine.GameState, it *gameengine.StackItem) {
		if c := bestCardBy(gs.Seats[it.Controller].Graveyard, isInstantOrSorcery); c != nil {
			gameengine.MoveCard(gs, c, it.Controller, "graveyard", "library_top", "treason_of_isengard")
		}
		gameengine.Amass(gs, it.Controller, 2, "orc")
	})
}
