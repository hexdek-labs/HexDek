package gameengine

// fund_generic_cost.go — paying a generic mana cost outside the active
// player's main phase.
//
// The tournament driver floats mana only for the active player's main
// phase, so in the upkeep every pool is empty. Cumulative upkeep (the
// generic ApplyCumulativeUpkeep and Mystic Remora's handler) checked only
// the floating pool and sacrificed: Mystic Remora was sacrificed at age 1
// with 8 untapped mana sources (tape r20 g1901 #973-#979; g1903 #79-#84,
// with City of Brass untapped). FundAndPayGenericCost taps the seat's own
// untapped sources first, the same lazy tapping instant-speed responses use
// (fundResponseMana), then pays.

// FundAndPayGenericCost taps seat's untapped mana sources as needed to
// make n mana available, then pays n generic. It taps nothing and returns
// false when the seat's sources can't cover n.
func FundAndPayGenericCost(gs *GameState, seat *Seat, n int, reason, cardName string) bool {
	if n <= 0 {
		return true
	}
	if gs == nil || seat == nil {
		return false
	}
	// Pre-check, so an unaffordable cost doesn't tap the board out for
	// nothing (the estimate counts floating mana too).
	if seat.ManaPool < n {
		if est := AvailableResponseManaEstimate(gs, seat); est.Total() < n {
			return false
		}
	}
	if !fundResponseMana(gs, seat, n, nil, &responseManaTrace{}) {
		return false
	}
	return PayGenericCost(gs, seat, n, "ability", reason, cardName)
}
