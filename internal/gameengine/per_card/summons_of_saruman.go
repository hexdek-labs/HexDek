package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerSummonsOfSaruman wires Summons of Saruman:
//
//	Amass Orcs X. Mill X cards. You may cast an instant or sorcery spell with
//	mana value X or less from among them without paying its mana cost.
//	Flashback—{3}{U}{R}, Exile X cards from your graveyard.
//
// Not shared: the only card that amasses, mills and casts for the same X,
// with X in its flashback cost.
func registerSummonsOfSaruman(r *Registry) {
	r.OnResolve("Summons of Saruman", func(gs *gameengine.GameState, it *gameengine.StackItem) {
		x := it.ChosenX
		s := gs.Seats[it.Controller]
		if it.CastZone == "graveyard" {
			// Flashback: X is the number of graveyard cards exiled as a cost.
			x = len(s.Graveyard)
			if x > 6 {
				x = 6
			}
			gameengine.ExileWorstGraveyardCards(gs, it.Controller, x)
		}
		if x <= 0 {
			return
		}
		gameengine.Amass(gs, it.Controller, x, "orc")
		n := x
		if n > len(s.Library) {
			n = len(s.Library)
		}
		milled := append([]*gameengine.Card(nil), s.Library[:n]...)
		gameengine.MillBatch(gs, []int{it.Controller}, x, spellAsSource(it))
		castBestForFree(gs, it.Controller, milled, "graveyard", it.Card.DisplayName(), false, func(c *gameengine.Card) bool {
			return isInstantOrSorcery(c) && cardCMC(c) <= x && cardInZone(s.Graveyard, c)
		})
	})
}
