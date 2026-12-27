package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Moonmist — {1}{G} Instant.
//
//	Transform all Humans. Prevent all combat damage that would be dealt
//	this turn by creatures other than Werewolves and Wolves.
//
// The card exports as a bare <long-tail:moonmist> placeholder with no
// handler, so it resolved doing nothing: no Human transformed (tape r15
// g1405 #1567: Ulrich and Wolfbitten Captive stayed front-face) and an
// attacking Satyr token's combat damage went through (tape r17 g1603
// #341-#344).
//
// The prevention is a damage replacement for the rest of this turn: it
// prevents combat damage from a source creature that is neither a Werewolf
// nor a Wolf (checked as the damage is dealt, so a Werewolf that
// transformed into a non-Werewolf would be prevented too), and it is
// removed at the next cleanup.

const moonmistName = "Moonmist"

func init() {
	registerMoonmist(Global())
	AddResetHook(registerMoonmist)
}

func registerMoonmist(r *Registry) {
	r.OnResolve(moonmistName, moonmistResolve)
}

func moonmistResolve(gs *gameengine.GameState, item *gameengine.StackItem) {
	if gs == nil || item == nil {
		return
	}
	transformed := 0
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range append([]*gameengine.Permanent(nil), s.Battlefield...) {
			if p == nil || p.Card == nil || p.PhasedOut || !gs.IsCreatureOf(p) || !gameengine.CardIsCreatureType(p.Card, "human") {
				continue
			}
			if gameengine.TransformPermanent(gs, p, "moonmist") {
				transformed++
			}
		}
	}
	turn := gs.Turn
	handler := "moonmist_prevention_turn_" + intToKey(turn)
	gs.RegisterDamageReplacement(&gameengine.DamageReplacement{
		HandlerID: handler,
		Fn: func(gs *gameengine.GameState, ctx *gameengine.DamageContext) {
			if gs.Turn != turn || ctx == nil {
				return
			}
			if ctx.Kind != gameengine.DamageCombatPlayer && ctx.Kind != gameengine.DamageCombatCreature {
				return
			}
			src := ctx.Source
			if src == nil || src.Card == nil {
				return
			}
			if gameengine.CardIsCreatureType(src.Card, "werewolf") || gameengine.CardIsCreatureType(src.Card, "wolf") {
				return
			}
			ctx.Prevented = true
			ctx.Amount = 0
			gs.LogEvent(gameengine.Event{
				Kind:   "damage_prevented",
				Seat:   src.Controller,
				Source: moonmistName,
				Details: map[string]interface{}{
					"source_card": src.Card.DisplayName(),
					"reason":      "moonmist",
				},
			})
		},
	})
	gs.RegisterDelayedTrigger(&gameengine.DelayedTrigger{
		TriggerAt:      "next_end_step",
		ControllerSeat: item.Controller,
		SourceCardName: moonmistName + " (prevention cleanup)",
		OneShot:        true,
		EffectFn: func(gs *gameengine.GameState) {
			removeDamageReplacementByHandler(gs, handler)
		},
	})
	emit(gs, "moonmist", moonmistName, map[string]interface{}{
		"seat": item.Controller, "transformed": transformed,
	})
}

// removeDamageReplacementByHandler drops the damage replacements
// registered under handler.
func removeDamageReplacementByHandler(gs *gameengine.GameState, handler string) {
	if gs == nil {
		return
	}
	out := gs.DamageReplacements[:0]
	for _, rep := range gs.DamageReplacements {
		if rep != nil && rep.HandlerID == handler {
			continue
		}
		out = append(out, rep)
	}
	for i := len(out); i < len(gs.DamageReplacements); i++ {
		gs.DamageReplacements[i] = nil
	}
	gs.DamageReplacements = out
}
