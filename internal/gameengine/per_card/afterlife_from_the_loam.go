package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerAfterlifeFromTheLoam wires Afterlife from the Loam:
//
//	Delve
//	For each player, choose up to one target creature card in that player's
//	graveyard. Put those cards onto the battlefield under your control.
//	They're Zombies in addition to their other types.
//
// Not shared: the only card that takes one creature from each graveyard and
// makes them Zombies.
func registerAfterlifeFromTheLoam(r *Registry) {
	r.OnResolve("Afterlife from the Loam", func(gs *gameengine.GameState, it *gameengine.StackItem) {
		var pick []*gameengine.Card
		for _, i := range gs.LivingSeats() {
			if c := bestDeadCreature(gs, []int{i}); c != nil {
				pick = append(pick, c)
			}
		}
		for _, p := range gameengine.ReturnGraveyardCardsUnderControl(gs, it.Controller, pick, "afterlife_from_the_loam") {
			gameengine.RegisterAddTypes(gs, p, []string{"zombie"}, gameengine.DurationPermanent, it.Card.DisplayName(), "zombie")
		}
	})
	castUseful("Afterlife from the Loam", func(gs *gameengine.GameState, _ int, _ *gameengine.Card) bool {
		n := 0
		for _, i := range gs.LivingSeats() {
			if bestDeadCreature(gs, []int{i}) != nil {
				n++
			}
		}
		return n >= 2
	})
}
