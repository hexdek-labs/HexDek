package tournament

import "github.com/hexdek/hexdek/internal/gameengine"

// tryCastOpeningSpell funds an early pilot-selected play before the
// fallback main-phase routine chooses colors across the entire hand.
func tryCastOpeningSpell(gs *gameengine.GameState, seat *gameengine.Seat) bool {
	pilot, ok := seat.Hat.(interface {
		ChooseOpeningSpell(*gameengine.GameState, int) *gameengine.Card
	})
	if !ok {
		return false
	}
	card := pilot.ChooseOpeningSpell(gs, seat.Idx)
	if card == nil {
		return false
	}
	reserve := reservedCyclingLand(gs, seat)
	plan, payable := gameengine.PlanOpeningLandPayment(gs, seat, card, seat.Battlefield, reserve)
	if !payable && reserve != nil {
		reserve = nil
		plan, payable = gameengine.PlanOpeningLandPayment(gs, seat, card, seat.Battlefield, nil)
	}
	if !payable {
		return false
	}
	sources, colors := []string{}, []string{}
	for _, tap := range plan {
		sources = append(sources, tap.Land.Card.DisplayName())
		colors = append(colors, tap.Color)
	}
	details := map[string]interface{}{
		"sources": sources, "colors": colors, "floating_before": gameengine.EnsureTypedPool(seat).Total(),
	}
	if reserve != nil {
		details["reserved_blue_source"] = reserve.Card.DisplayName()
	}
	gs.LogEvent(gameengine.Event{Kind: "opening_spell_payment", Seat: seat.Idx, Source: card.DisplayName(), Details: details})

	for _, tap := range plan {
		observation := gs.Legality.BeginActivation(gs, seat.Idx, tap.Land, -1, nil)
		if !gameengine.TapLandForColor(gs, seat, tap.Land, tap.Color) {
			if observation != nil {
				gs.Legality.AbandonObservation(observation)
			}
			return false
		}
		if observation != nil {
			observation.SetNoStackReason("mana_ability")
			gs.Legality.FinishActivation(gs, observation, nil)
		}
	}
	return gameengine.CastSpell(gs, seat.Idx, card, nil) == nil
}
