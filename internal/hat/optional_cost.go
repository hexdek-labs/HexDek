package hat

import "github.com/hexdek/hexdek/internal/gameengine"

// optional_cost.go — every Hat's answer to "your own ability offers an
// optional mana payment: pay it?" (gameengine.OptionalCostPayer:
// Springheart Nantuko's "you may pay {1}{G}", kicker-style riders).

var (
	_ gameengine.OptionalCostPayer = (*YggdrasilHat)(nil)
	_ gameengine.OptionalCostPayer = (*GreedyHat)(nil)
	_ gameengine.OptionalCostPayer = (*PokerHat)(nil)
	_ gameengine.OptionalCostPayer = (*OctoHat)(nil)
	_ gameengine.OptionalCostPayer = (*MCTSHat)(nil)
)

// ChooseOptionalPayment — baseline: the engine default (pay when affordable).
func (*GreedyHat) ChooseOptionalPayment(gs *gameengine.GameState, seatIdx int, offer gameengine.OptionalCostOffer) bool {
	return gameengine.DefaultOptionalCostDecision(gs, seatIdx, offer)
}

// ChooseOptionalPayment — baseline: the engine default.
func (*OctoHat) ChooseOptionalPayment(gs *gameengine.GameState, seatIdx int, offer gameengine.OptionalCostOffer) bool {
	return gameengine.DefaultOptionalCostDecision(gs, seatIdx, offer)
}

// ChooseOptionalPayment defers to the wrapped Hat.
func (h *MCTSHat) ChooseOptionalPayment(gs *gameengine.GameState, seatIdx int, offer gameengine.OptionalCostOffer) bool {
	if p, ok := h.Inner.(gameengine.OptionalCostPayer); ok && p != nil {
		return p.ChooseOptionalPayment(gs, seatIdx, offer)
	}
	return gameengine.DefaultOptionalCostDecision(gs, seatIdx, offer)
}

// ChooseOptionalPayment pays when affordable, except that in its own main
// phase it keeps enough mana for the cheapest spell in hand (it does not
// tap out of its turn for a rider).
func (h *YggdrasilHat) ChooseOptionalPayment(gs *gameengine.GameState, seatIdx int, offer gameengine.OptionalCostOffer) bool {
	if !gameengine.DefaultOptionalCostDecision(gs, seatIdx, offer) {
		return false
	}
	if gs == nil || gs.Active != seatIdx || gs.Phase != "main" || seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil {
		return true
	}
	seat := gs.Seats[seatIdx]
	have := gameengine.AvailableManaEstimate(gs, seat)
	cheapest := -1
	for _, c := range seat.Hand {
		if c == nil || cardHasTypeWord(c, "land") {
			continue
		}
		if mv := c.EffectiveCMC(); cheapest < 0 || mv < cheapest {
			cheapest = mv
		}
	}
	if cheapest < 0 || cheapest > have {
		return true
	}
	return have-offer.ManaValue >= cheapest
}
