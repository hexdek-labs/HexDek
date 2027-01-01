package gameengine

// unless_pay_offer.go — the decision "another player's card offers you a
// payment; do you pay to stop what it does?"
//
//	Mana Leak / Force Spike   "Counter target spell unless its controller
//	                           pays {N}."
//	Rhystic Study             "you may draw a card unless that player pays
//	                           {1}."
//	Frost Titan               "counter that spell or ability unless its
//	                           controller pays {2}."
//
// Before this file each site made the choice for the paying player with a
// fixed rule: counterspells always paid when able, Rhystic Study's printed
// line never paid, Frost Titan's never paid, and the per-card handlers each
// had a rule of their own. The choice belongs to the paying player (the
// card says "unless that player pays"), so every site now asks that
// player's Hat through OfferUnlessPayment, and the answer is recorded in
// the resolution's effect chain so "if they do" / "if that player doesn't"
// sentences read it (counter_unless_riders.go).

// UnlessPayStake names what happens to the paying player when they don't
// pay. Hats weigh the stake against the mana.
type UnlessPayStake string

const (
	// StakeCounterSpell — their spell (or ability) is countered.
	StakeCounterSpell UnlessPayStake = "counter_spell"
	// StakeOpponentDraws — the asking card's controller draws a card.
	StakeOpponentDraws UnlessPayStake = "opponent_draws"
	// StakeEffect — the printed effect in Effect happens to them (or for
	// the asking player): "that player loses 2 life", "you create a
	// Treasure token".
	StakeEffect UnlessPayStake = "effect"
	// StakeForgoBenefit — paying gets the payer the effect in Effect
	// ("they may pay {1}. If they do, they draw a card"); not paying
	// forgoes it.
	StakeForgoBenefit UnlessPayStake = "forgo_benefit"
)

// UnlessPayOffer is one "unless that player pays" choice.
type UnlessPayOffer struct {
	// Source is the name of the card that makes the offer.
	Source string
	// SourceSeat is the seat controlling that card (-1 when unknown).
	SourceSeat int
	// Amount is the generic mana asked for.
	Amount int
	// Stake is what happens to the payer when they don't pay.
	Stake UnlessPayStake
	// Spell is the payer's spell or ability at risk for
	// StakeCounterSpell (nil otherwise).
	Spell *StackItem
	// Effect is the printed effect text for StakeEffect /
	// StakeForgoBenefit ("" when unknown).
	Effect string
}

// UnlessPayer is the optional Hat decision for an UnlessPayOffer. Every
// Hat in internal/hat and the benchmark's scripted player implement it;
// a Hat without it gets DefaultUnlessPayDecision. The engine only asks
// when the payer can afford the amount, and pays for them on true.
//
// Implementations MUST NOT mutate gs.
type UnlessPayer interface {
	ChooseUnlessPay(gs *GameState, seatIdx int, offer UnlessPayOffer) bool
}

// UnlessPayAffordable reports whether seat can make amount generic mana
// available (floating mana plus its untapped sources).
func UnlessPayAffordable(gs *GameState, seatIdx, amount int) bool {
	if amount <= 0 {
		return true
	}
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return false
	}
	seat := gs.Seats[seatIdx]
	if seat == nil || seat.Lost {
		return false
	}
	if seat.ManaPool >= amount {
		return true
	}
	est := AvailableResponseManaEstimate(gs, seat)
	return est.Total() >= amount
}

// unlessStakeValue is a rough mana value of letting the stake happen.
func unlessStakeValue(offer UnlessPayOffer) int {
	switch offer.Stake {
	case StakeCounterSpell:
		// Saving a spell you already paid for beats keeping the mana.
		return 1 << 20
	case StakeOpponentDraws:
		return 2
	case StakeEffect, StakeForgoBenefit:
		return stakeEffectValue(offer.Effect)
	}
	return 0
}

// DefaultUnlessPayDecision is the baseline answer: pay when affordable and
// the stake is worth at least the mana (a countered spell always is; an
// opponent's extra card is worth about two mana, so Rhystic Study's {1} is
// paid and Mystic Remora's {4} is not; a Treasure about one, so Smothering
// Tithe's {2} is not).
func DefaultUnlessPayDecision(gs *GameState, seatIdx int, offer UnlessPayOffer) bool {
	if offer.Amount <= 0 {
		return true
	}
	if !UnlessPayAffordable(gs, seatIdx, offer.Amount) {
		return false
	}
	return offer.Amount <= unlessStakeValue(offer)
}

// OfferUnlessPayment asks payerSeat whether to pay offer.Amount and, when
// they agree and can, pays it from their floating mana and then their
// untapped sources. It reports whether the cost was paid, and records the
// result for this resolution's "if they do / don't" sentences. An amount
// of 0 is always paid.
func OfferUnlessPayment(gs *GameState, payerSeat int, offer UnlessPayOffer) bool {
	paid := offerUnlessPayment(gs, payerSeat, offer)
	chainRecordUnlessPaid(gs, paid)
	return paid
}

func offerUnlessPayment(gs *GameState, payerSeat int, offer UnlessPayOffer) bool {
	offer.Amount = max(offer.Amount, 0)
	if offer.Amount == 0 {
		return true
	}
	if gs == nil || payerSeat < 0 || payerSeat >= len(gs.Seats) {
		return false
	}
	seat := gs.Seats[payerSeat]
	if seat == nil || seat.Lost {
		return false
	}
	affordable := UnlessPayAffordable(gs, payerSeat, offer.Amount)
	wants := false
	if affordable {
		if p, ok := seat.Hat.(UnlessPayer); ok && p != nil {
			wants = p.ChooseUnlessPay(gs, payerSeat, offer)
		} else {
			wants = DefaultUnlessPayDecision(gs, payerSeat, offer)
		}
	}
	paid := false
	if wants {
		if seat.ManaPool >= offer.Amount {
			paid = PayGenericCost(gs, seat, offer.Amount, "ability", "unless_cost", offer.Source)
		}
		if !paid {
			paid = FundAndPayGenericCost(gs, seat, offer.Amount, "unless_cost", offer.Source)
		}
		if paid {
			gs.Legality.NoteManaSpend(payerSeat, offer.Amount) // aux payment, not a spell cost
		}
	}
	gs.LogEvent(Event{
		Kind:   "unless_pay_choice",
		Seat:   payerSeat,
		Target: offer.SourceSeat,
		Source: offer.Source,
		Amount: offer.Amount,
		Details: map[string]interface{}{
			"stake":      string(offer.Stake),
			"affordable": affordable,
			"chose_pay":  wants,
			"paid":       paid,
		},
	})
	return paid
}

// resolvingItemSource names the card whose spell or ability is resolving
// and its controller, for an offer made mid-resolution.
func resolvingItemSource(gs *GameState) (string, int) {
	if gs == nil || len(gs.resolvingItems) == 0 {
		return "", -1
	}
	it := gs.resolvingItems[len(gs.resolvingItems)-1]
	if it == nil {
		return "", -1
	}
	name := ""
	if it.Card != nil {
		name = it.Card.DisplayName()
	} else if it.Source != nil && it.Source.Card != nil {
		name = it.Source.Card.DisplayName()
	}
	return name, it.Controller
}
