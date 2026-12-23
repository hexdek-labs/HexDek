package per_card

import "github.com/hexdek/hexdek/internal/gameengine"

func init() {
	registerInspiringCall(Global())
	AddResetHook(registerInspiringCall)
}

func registerInspiringCall(r *Registry) {
	r.OnResolve("Inspiring Call", inspiringCallResolve)
}

// The parser does not bind "those creatures" to the qualifying creatures.
// Snapshot the set on resolution, use the canonical draw pipeline, and grant
// the temporary keyword to the same objects via the continuous-effect layer.
func inspiringCallResolve(gs *gameengine.GameState, item *gameengine.StackItem) {
	if gs == nil || item == nil || item.Controller < 0 || item.Controller >= len(gs.Seats) || gs.Seats[item.Controller] == nil {
		return
	}
	defer gameengine.EndTriggerBatch(gs, gameengine.BeginTriggerBatch(gs))
	var creatures []*gameengine.Permanent
	for _, p := range gs.Seats[item.Controller].Battlefield {
		if p != nil && !p.PhasedOut && gs.IsCreatureOf(p) && p.Counters["+1/+1"] > 0 {
			creatures = append(creatures, p)
		}
	}
	src := &gameengine.Permanent{Card: item.Card, Controller: item.Controller}
	gameengine.DrawN(gs, item.Controller, len(creatures), src)
	for _, p := range creatures {
		gameengine.RegisterGrantKeyword(gs, p, "indestructible", gameengine.DurationEndOfTurn, "Inspiring Call", "counter_bearers")
	}
}
