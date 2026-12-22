package tournament

import "github.com/hexdek/hexdek/internal/gameengine"

// Use the land planner when the ordinary castable list can be planned
// completely. Preserve the existing funding path for other casting modes and
// mana sources which have their own activation requirements.
func canPlanMainPhaseLandCasts(gs *gameengine.GameState, seat *gameengine.Seat) bool {
	if gs.CommanderFormat && len(seat.CommandZone) != 0 {
		return false
	}
	for _, card := range seat.Graveyard {
		if gameengine.HasEscape(card) || gameengine.HasFlashback(card) {
			return false
		}
	}
	pool := gameengine.EnsureTypedPool(seat)
	if pool.Any != 0 || len(pool.Restricted) != 0 {
		return false
	}
	for _, card := range seat.Hand {
		if card == nil || isLand(card) {
			continue
		}
		if card.IsMDFC() || (!hasNoManaCost(card) && !gameengine.FixedLandSpellCost(card)) {
			return false
		}
	}
	for _, permanent := range seat.Battlefield {
		if permanent != nil && !permanent.Tapped && !permanent.PhasedOut &&
			gameengine.IsArtifactOnly(permanent) && !gameengine.ArtifactHasDestructiveCost(permanent) &&
			gameengine.ArtifactManaPotential(permanent) > 0 {
			return false
		}
	}
	return true
}

func reservedCyclingLand(gs *gameengine.GameState, seat *gameengine.Seat) *gameengine.Permanent {
	if pilot, ok := seat.Hat.(interface {
		ChooseEndStepCycling(*gameengine.GameState, int) *gameengine.Card
	}); ok && pilot.ChooseEndStepCycling(gs, seat.Idx) != nil {
		for _, land := range seat.Battlefield {
			if land != nil && !land.Tapped && !land.PhasedOut && land.IsLand() &&
				gameengine.LandCanProduceColor(land.Card, "U") {
				return land
			}
		}
	}
	return nil
}

func tapPlannedSpellLands(gs *gameengine.GameState, seat *gameengine.Seat, plan []gameengine.SpellLandTap) bool {
	for _, tap := range plan {
		observation := gs.Legality.BeginActivation(gs, seat.Idx, tap.Land, -1, nil)
		if !gameengine.TapLandForColor(gs, seat, tap.Land, tap.Color) {
			if observation != nil {
				gs.Legality.AbandonObservation(observation)
			}
			return false
		}
		if observation != nil {
			gs.Legality.FinishActivation(gs, observation, nil)
		}
	}
	return true
}
