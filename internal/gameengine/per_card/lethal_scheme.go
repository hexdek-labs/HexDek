package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerLethalScheme wires Lethal Scheme:
//
//	Convoke
//	Destroy target creature or planeswalker. Each creature that convoked this
//	spell connives.
//
// Not shared: the exporter keeps this card as two per-card markers, so there
// is no text for the shared destroy to read.
func registerLethalScheme(r *Registry) {
	r.OnResolve("Lethal Scheme", func(gs *gameengine.GameState, it *gameengine.StackItem) {
		if t := announcedCreatureOrBest(gs, it, nil); t != nil {
			gameengine.DestroyPermanent(gs, t, spellAsSource(it))
		}
	})
	castUseful("Lethal Scheme", opponentHasCreature)
}
