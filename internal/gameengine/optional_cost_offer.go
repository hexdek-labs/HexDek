package gameengine

// optional_cost_offer.go — "you may pay {1}{G}. If you do, ..." (Springheart
// Nantuko, Forge of Heroes' kin, every kicker-style optional mana payment
// the parser files as paid_optional_cost). The payment used only mana
// already floating and never asked the player: with an empty pool (the
// normal state when a trigger resolves) it was never paid, and with mana
// floating it was always paid. Now the player who would pay decides
// (OptionalCostPayer, answered by every Hat and the benchmark script
// player), and a yes taps that player's mana sources as needed before the
// cost is paid (CR 601.2g, 601.2h: mana abilities are activated, then the cost
// is paid).

// OptionalCostOffer describes one "you may pay <mana>" choice.
type OptionalCostOffer struct {
	// Source names the card whose ability offers the payment.
	Source string
	// Cost is the mana cost, upper-case ("{1}{G}").
	Cost string
	// ManaValue is the total mana the cost needs.
	ManaValue int
}

// OptionalCostPayer is implemented by a player that chooses whether to
// pay an optional mana cost of its own ability.
type OptionalCostPayer interface {
	ChooseOptionalPayment(gs *GameState, seatIdx int, offer OptionalCostOffer) bool
}

// OptionalCostAffordable reports whether the seat's floating mana plus its
// untapped sources cover the offer's mana value.
func OptionalCostAffordable(gs *GameState, seatIdx int, offer OptionalCostOffer) bool {
	if offer.ManaValue <= 0 {
		return true
	}
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil || gs.Seats[seatIdx].Lost {
		return false
	}
	seat := gs.Seats[seatIdx]
	return seat.ManaPool >= offer.ManaValue || AvailableManaEstimate(gs, seat) >= offer.ManaValue
}

// DefaultOptionalCostDecision pays whenever it can: the optional cost buys
// its payer's own effect.
func DefaultOptionalCostDecision(gs *GameState, seatIdx int, offer OptionalCostOffer) bool {
	return OptionalCostAffordable(gs, seatIdx, offer)
}

// chooseOptionalCost asks the seat's player, falling back to the default.
func chooseOptionalCost(gs *GameState, seatIdx int, offer OptionalCostOffer) bool {
	if !OptionalCostAffordable(gs, seatIdx, offer) {
		return false
	}
	seat := gs.Seats[seatIdx]
	if p, ok := seat.Hat.(OptionalCostPayer); ok && p != nil {
		return p.ChooseOptionalPayment(gs, seatIdx, offer)
	}
	return DefaultOptionalCostDecision(gs, seatIdx, offer)
}
