package tournament

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Use the land planner when the ordinary castable list can be planned
// completely. Preserve the existing funding path for other casting modes and
// mana sources which have their own activation requirements.
func canPlanMainPhaseLandCasts(gs *gameengine.GameState, seat *gameengine.Seat) bool {
	// The land planner can hold back one land only.
	if len(manaForCombat(gs, seat)) > 0 {
		return false
	}
	if gs.CommanderFormat && len(seat.CommandZone) != 0 {
		return false
	}
	for _, card := range seat.Graveyard {
		if gameengine.HasEscape(card) || gameengine.HasFlashback(card) {
			return false
		}
	}
	// A card castable from exile under a grant goes through CastFromZone
	// (exileGrantCandidates, #1325), which the land planner doesn't fund.
	gameengine.RefreshStaticCastOffers(gs, seat.Idx)
	for card, grant := range gs.ZoneCastGrants {
		if card != nil && grant != nil && (strings.EqualFold(grant.Zone, gameengine.ZoneExile) || strings.EqualFold(grant.Zone, gameengine.ZoneGraveyard) || strings.EqualFold(grant.Zone, gameengine.ZoneLibrary)) &&
			(grant.RequireController < 0 || grant.RequireController == seat.Idx) {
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
		if _, ok := gameengine.EvokeManaCost(gs, seat.Idx, card); ok {
			return false // the planner only knows the printed cost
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
		// The land planner reads a land's own abilities only (#1297: not
		// one granted by Gift of Paradise / Chromatic Lantern).
		if permanent != nil && permanent.IsLand() && gameengine.HasGrantedManaAbility(gs, permanent) {
			return false
		}
		// Nor does it model filter lands (#1280).
		if permanent != nil && !permanent.Tapped && permanent.IsLand() && gameengine.IsFilterLand(permanent.Card) {
			return false
		}
		// Nor a land whose one tap adds two or more mana (bounce lands):
		// it plans one pip per land and would tap a second land for the
		// pip the bounce land's other mana already covers.
		if permanent != nil && !permanent.Tapped && permanent.IsLand() && gameengine.IsMultiManaLand(permanent.Card) {
			return false
		}
		// Nor a land whose mana may be spent only on some spells (Castle
		// Doom, Ancient Ziggurat, Mishra's Workshop): the planner reads
		// only its unrestricted mana.
		if permanent != nil && !permanent.Tapped && permanent.IsLand() && gameengine.SpendRestrictedLand(permanent.Card) {
			return false
		}
		// Nor a land that lost its printed abilities (Imprisoned in the
		// Moon, Song of the Dryads): it reads the printed card.
		if permanent != nil && !permanent.Tapped && permanent.IsLand() && gameengine.LandManaOverridden(gs, permanent) {
			return false
		}
		// The land planner can't fund from a mana creature either.
		if permanent != nil && !permanent.Tapped && !permanent.PhasedOut && !permanent.IsLand() &&
			!gameengine.IsArtifactOnly(permanent) && (gameengine.FreeTapManaAbilityIndex(permanent) >= 0 ||
			gameengine.HasGrantedManaAbility(gs, permanent)) {
			return false
		}
	}
	return true
}

func reservedCyclingLand(gs *gameengine.GameState, seat *gameengine.Seat) *gameengine.Permanent {
	if pilot, ok := seat.Hat.(interface {
		ChooseEndStepCycling(*gameengine.GameState, int) *gameengine.Card
	}); ok {
		card := pilot.ChooseEndStepCycling(gs, seat.Idx)
		if plan, payable := gameengine.PlanCyclingPayment(seat, card, true); payable && len(plan) > 0 {
			return plan[0].Land
		}
	}
	return nil
}

func tapPlannedManaLands(gs *gameengine.GameState, seat *gameengine.Seat, plan []gameengine.SpellLandTap) bool {
	for _, tap := range plan {
		observation := gs.Legality.BeginActivation(gs, seat.Idx, tap.Land, -1, nil)
		if !gameengine.TapLandForColor(gs, seat, tap.Land, tap.Color) {
			if observation != nil {
				gs.Legality.AbandonObservation(observation)
			}
			return false
		}
		if observation != nil {
			// A land's mana ability resolves inline (CR 605.3a); declare it
			// so the legality validator does not read the missing stack item
			// as a denied response window.
			observation.SetNoStackReason("mana_ability")
			gs.Legality.FinishActivation(gs, observation, nil)
		}
	}
	return true
}
