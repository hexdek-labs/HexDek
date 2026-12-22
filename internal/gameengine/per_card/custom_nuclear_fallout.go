package per_card

import (
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

const nuclearFalloutName = "Nuclear Fallout"

func init() {
	registerNuclearFallout(Global())
	AddResetHook(registerNuclearFallout)
}

func registerNuclearFallout(r *Registry) {
	r.OnResolve(nuclearFalloutName, nuclearFalloutResolve)
}

func nuclearFalloutResolve(gs *gameengine.GameState, item *gameengine.StackItem) {
	x := item.ChosenX
	if x <= 0 {
		return
	}
	src := &gameengine.Permanent{Card: item.Card, Controller: item.Controller}
	gameengine.ResolveEffect(gs, src, &gameast.Buff{
		Power: -2*x, Toughness: -2*x,
		Target: gameast.Filter{Base: "creature", Quantifier: "all"},
	})
	gameengine.ResolveEffect(gs, src, &gameast.CounterMod{
		Op: "put", Count: *gameast.NumInt(x), CounterKind: "rad",
		Target: gameast.Filter{Base: "player", Quantifier: "all"},
	})
}
