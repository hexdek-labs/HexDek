package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerDispatch wires Dispatch:
//
//	Tap target creature.
//	Metalcraft — If you control three or more artifacts, exile that creature.
//
// Not shared: 3 cards have a metalcraft effect on the same target, each with
// another one.
func registerDispatch(r *Registry) {
	r.OnResolve("Dispatch", func(gs *gameengine.GameState, it *gameengine.StackItem) {
		t := announcedCreatureOrBest(gs, it, nil)
		if t == nil {
			return
		}
		tapByEffect(gs, t, it.Card.DisplayName())
		if artifactCount(gs, it.Controller) >= 3 {
			gameengine.ExilePermanent(gs, t, spellAsSource(it))
		}
	})
	castUseful("Dispatch", func(gs *gameengine.GameState, seat int, c *gameengine.Card) bool {
		return artifactCount(gs, seat) >= 3 && opponentHasCreature(gs, seat, c)
	})

}

func artifactCount(gs *gameengine.GameState, seat int) (n int) {
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && !p.PhasedOut && gs.HasTypeOf(p, "artifact") {
			n++
		}
	}
	return
}
