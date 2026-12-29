package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerDeflectingPalm wires Deflecting Palm:
//
//	The next time a source of your choice would deal damage to you this turn,
//	prevent that damage. If damage is prevented this way, Deflecting Palm
//	deals that much damage to that source's controller.
//
// Not shared: the parser drops the second half; prevention itself is the
// engine's shield (AfterPrevent).
func registerDeflectingPalm(r *Registry) {
	r.OnResolve("Deflecting Palm", deflectingPalm)
}

// deflectingPalm: "The next time a source of your choice would deal damage to
// you this turn, prevent that damage. If damage is prevented this way,
// Deflecting Palm deals that much damage to that source's controller."
//
// The chosen source is the strongest creature attacking the caster.
// Without one, the next damage from any opponent's source is taken instead.
func deflectingPalm(gs *gameengine.GameState, item *gameengine.StackItem) {
	if gs == nil || item == nil || item.Card == nil {
		return
	}
	seat, name := item.Controller, item.Card.DisplayName()
	gameengine.AddPreventionShield(gs, gameengine.PreventionShield{
		TargetSeat: seat, Amount: -1, SourceCard: name, ExpiresEndOfTurn: true,
		OthersSourcesOnly: true, NextInstance: true, OnlySource: strongestAttackerOn(gs, seat),
		AfterPrevent: func(gs *gameengine.GameState, src *gameengine.Permanent, amount int) {
			if src != nil {
				gameengine.DealDamage(gs, src.Controller, amount, name)
			}
		},
	})
}

// strongestAttackerOn returns the creature with the highest power attacking
// seat, or nil.
func strongestAttackerOn(gs *gameengine.GameState, seat int) *gameengine.Permanent {
	var best *gameengine.Permanent
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range s.Battlefield {
			if p == nil || !p.IsAttacking() {
				continue
			}
			if def, ok := gameengine.AttackerDefender(p); !ok || def != seat {
				continue
			}
			if best == nil || gs.PowerOf(p) > gs.PowerOf(best) {
				best = p
			}
		}
	}
	return best
}
