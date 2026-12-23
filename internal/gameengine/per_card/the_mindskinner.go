package per_card

import (
	"slices"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func init() {
	gameengine.PlayerDamagePreventionEffectsHook = mindskinnerPreventionEffects
}

func mindskinnerPreventionEffects(gs *gameengine.GameState, src *gameengine.Permanent, targetSeat int) []gameengine.PlayerDamagePrevention {
	controller := src.Controller
	if controller < 0 || controller >= len(gs.Seats) || controller == targetSeat || gs.Seats[controller] == nil {
		return nil
	}
	var effects []gameengine.PlayerDamagePrevention
	for _, perm := range gs.Seats[controller].Battlefield {
		if perm == nil || perm.Card == nil || perm.Controller != controller || perm.PhasedOut ||
			!slices.Contains(lookupCandidates(perm.Card.DisplayName()), "the mindskinner") ||
			gameengine.IsFaceDown(perm) || gs.HasLostAllAbilities(perm) {
			continue
		}
		opponents := gs.Opponents(controller)
		if !slices.Contains(opponents, targetSeat) {
			return nil
		}
		effects = append(effects, gameengine.PlayerDamagePrevention{
			Source: perm,
			AfterDamage: func(gs *gameengine.GameState, prevented int) {
				gameengine.MillBatch(gs, opponents, prevented, perm)
			},
		})
	}
	return effects
}
