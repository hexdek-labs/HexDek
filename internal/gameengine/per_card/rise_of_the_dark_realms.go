package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerRiseOfTheDarkRealms wires Rise of the Dark Realms:
//
//	Put all creature cards from all graveyards onto the battlefield under your
//	control.
//
// Not shared: 5 cards return all creatures from all graveyards, the others
// inside a saga, an emblem or a loyalty ability.
func registerRiseOfTheDarkRealms(r *Registry) {
	r.OnResolve("Rise of the Dark Realms", func(gs *gameengine.GameState, it *gameengine.StackItem) {
		var all []*gameengine.Card
		for _, c := range allGraveyardCards(gs) {
			if cardHasType(c, "creature") {
				all = append(all, c)
			}
		}
		gameengine.ReturnGraveyardCardsUnderControl(gs, it.Controller, all, "rise_of_the_dark_realms")
	})
	castUseful("Rise of the Dark Realms", func(gs *gameengine.GameState, _ int, _ *gameengine.Card) bool {
		n := 0
		for _, c := range allGraveyardCards(gs) {
			if cardHasType(c, "creature") {
				n++
			}
		}
		return n >= 3
	})
}
