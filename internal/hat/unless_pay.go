package hat

import "github.com/hexdek/hexdek/internal/gameengine"

// unless_pay.go — every Hat's answer to "another player's card offers you
// a payment: pay to stop what it does?" (gameengine.UnlessPayer: Mana
// Leak, Rhystic Study, Frost Titan ...).

var (
	_ gameengine.UnlessPayer = (*YggdrasilHat)(nil)
	_ gameengine.UnlessPayer = (*GreedyHat)(nil)
	_ gameengine.UnlessPayer = (*PokerHat)(nil)
	_ gameengine.UnlessPayer = (*OctoHat)(nil)
	_ gameengine.UnlessPayer = (*MCTSHat)(nil)
)

// ChooseUnlessPay — baseline: the engine default (pay when affordable and
// the stake is worth the mana).
func (*GreedyHat) ChooseUnlessPay(gs *gameengine.GameState, seatIdx int, offer gameengine.UnlessPayOffer) bool {
	return gameengine.DefaultUnlessPayDecision(gs, seatIdx, offer)
}

// ChooseUnlessPay — baseline: the engine default.
func (*OctoHat) ChooseUnlessPay(gs *gameengine.GameState, seatIdx int, offer gameengine.UnlessPayOffer) bool {
	return gameengine.DefaultUnlessPayDecision(gs, seatIdx, offer)
}

// ChooseUnlessPay defers to the wrapped Hat.
func (h *MCTSHat) ChooseUnlessPay(gs *gameengine.GameState, seatIdx int, offer gameengine.UnlessPayOffer) bool {
	if p, ok := h.Inner.(gameengine.UnlessPayer); ok && p != nil {
		return p.ChooseUnlessPay(gs, seatIdx, offer)
	}
	return gameengine.DefaultUnlessPayDecision(gs, seatIdx, offer)
}

// ChooseUnlessPay pays to save its own spell whenever it can. For a
// smaller stake (an opponent's extra card) it pays only when the stake is
// worth the mana AND, in its own main phase, paying still leaves enough
// mana for the cheapest spell in hand — it does not tap out of its turn
// to deny one card.
func (h *YggdrasilHat) ChooseUnlessPay(gs *gameengine.GameState, seatIdx int, offer gameengine.UnlessPayOffer) bool {
	if !gameengine.DefaultUnlessPayDecision(gs, seatIdx, offer) {
		return false
	}
	if offer.Stake == gameengine.StakeCounterSpell || gs == nil {
		return true
	}
	if gs.Active != seatIdx || gs.Phase != "main" || seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return true
	}
	seat := gs.Seats[seatIdx]
	if seat == nil {
		return true
	}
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
		return true // nothing in hand it could cast anyway
	}
	return have-offer.Amount >= cheapest
}

func cardHasTypeWord(c *gameengine.Card, t string) bool {
	for _, x := range c.Types {
		if x == t {
			return true
		}
	}
	return false
}
