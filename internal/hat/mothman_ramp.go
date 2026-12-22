package hat

import "github.com/hexdek/hexdek/internal/gameengine"

func mothmanEarlyRamp(gs *gameengine.GameState, seat int, cards []*gameengine.Card) *gameengine.Card {
	if !isMothmanPilot(gs, seat) || gs.Turn > 4*len(gs.Seats) {
		return nil
	}
	for _, card := range cards {
		switch card.DisplayName() {
		case "Farseek", "Nature's Lore", "Rampant Growth":
			return card
		}
	}
	return nil
}

// ChooseEntryLifePayment spends life for an early Library or ramp play.
func (h *YggdrasilHat) ChooseEntryLifePayment(gs *gameengine.GameState, seat int, land *gameengine.Permanent, _ int) bool {
	player := gs.Seats[seat]
	if !isMothmanPilot(gs, seat) {
		return player.Life > 5
	}
	if player.Life <= 8 {
		return false
	}
	estimate := gameengine.AvailableResponseManaEstimate(gs, player)
	for _, card := range player.Hand {
		if card == nil {
			continue
		}
		switch card.DisplayName() {
		case "Sylvan Library", "Farseek", "Nature's Lore", "Rampant Growth", "Black Market Connections":
			// The as-enters handler sees the land in the estimate.
			cost := gameengine.CalculateTotalCost(gs, card, seat)
			if cost > 0 && estimate.Total() == cost &&
				gameengine.CanPayCounterResponse(estimate, card, cost, false) {
				return true
			}
		}
	}
	return false
}
