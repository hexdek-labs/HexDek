package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Mirrorform — {4}{U}{U} Instant.
//
//	Each nonland permanent you control becomes a copy of target non-Aura
//	permanent.
//
// The sentence parsed to a "becomes_copy:" parsed_effect_residual that
// nothing executes, so the 6-mana spell did nothing (tape r4 g303
// #758-761).
//
// Target policy: the best non-Aura permanent the caster may target —
// a nonlegendary one first (copies of a legendary permanent die to the
// legend rule), then a creature, then the highest mana value. The copy
// is permanent and goes through CopyPermanentLayered (CR 707.2 copiable
// values, layer 1).
func init() {
	registerMirrorform(Global())
	AddResetHook(registerMirrorform)
}

func registerMirrorform(r *Registry) {
	r.OnResolve("Mirrorform", mirrorformResolve)
}

func mirrorformBetter(gs *gameengine.GameState, a, b *gameengine.Permanent) bool {
	al, bl := a.IsLegendary(), b.IsLegendary()
	if al != bl {
		return !al
	}
	ac, bc := gs.HasTypeOf(a, "creature"), gs.HasTypeOf(b, "creature")
	if ac != bc {
		return ac
	}
	return gameengine.ManaCostOf(a.Card) > gameengine.ManaCostOf(b.Card)
}

func mirrorformResolve(gs *gameengine.GameState, item *gameengine.StackItem) {
	const slug = "mirrorform"
	if gs == nil || item == nil {
		return
	}
	seat := item.Controller
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return
	}
	var target *gameengine.Permanent
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range s.Battlefield {
			if p == nil || p.Card == nil || p.PhasedOut || gs.HasSubtypeOf(p, "aura") {
				continue
			}
			if !gameengine.CanBeTargetedBy(gs, p, seat) {
				continue
			}
			if target == nil || mirrorformBetter(gs, p, target) {
				target = p
			}
		}
	}
	if target == nil {
		emitFail(gs, slug, "Mirrorform", "no_legal_target", nil)
		return
	}
	var copied []string
	for _, p := range append([]*gameengine.Permanent(nil), gs.Seats[seat].Battlefield...) {
		if p == nil || p == target || p.Card == nil || p.PhasedOut || gs.HasTypeOf(p, "land") {
			continue
		}
		copied = append(copied, p.Card.DisplayName())
		gameengine.CopyPermanentLayered(gs, p, target, gameengine.DurationPermanent)
	}
	emit(gs, slug, "Mirrorform", map[string]interface{}{
		"seat":   seat,
		"target": target.Card.DisplayName(),
		"copied": copied,
	})
}
