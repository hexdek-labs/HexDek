package tournament

import "github.com/hexdek/hexdek/internal/gameengine"

// Offer cycling on the end step immediately before the selected player's turn.
func runEndStepCycling(gs *gameengine.GameState) {
	order := gameengine.APNAPOrder(gs)
	if len(order) < 2 {
		return
	}
	seat := gs.Seats[order[1]]
	policy, ok := seat.Hat.(interface {
		ChooseEndStepCycling(*gameengine.GameState, int) *gameengine.Card
	})
	if !ok || seat.Lost || seat.LeftGame {
		return
	}
	card := policy.ChooseEndStepCycling(gs, seat.Idx)
	if card == nil {
		return
	}
	plan, payable := gameengine.PlanCyclingPayment(seat, card, false)
	if payable && tapPlannedManaLands(gs, seat, plan) {
		_ = gameengine.ActivateCycling(gs, seat.Idx, card)
	}
}
