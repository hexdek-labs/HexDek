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
	// Life is life asked for ("unless they pay 7 life"), paid along with
	// Amount — or instead of it when EitherCost ("{1} or 1 life").
	Life       int
	EitherCost bool
	// ManaCost is the printed mana cost when it has coloured pips
	// ("{R}{R}", "{U}"); Amount is then its mana value.
	ManaCost string
}

// unlessManaAffordable is UnlessPayAffordable for the offer's mana part,
// coloured pips included.
func unlessManaAffordable(gs *GameState, seatIdx int, offer UnlessPayOffer) bool {
	if offer.ManaCost == "" || !activationHasColoredPips(offer.ManaCost) {
		return UnlessPayAffordable(gs, seatIdx, offer.Amount)
	}
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil || gs.Seats[seatIdx].Lost {
		return false
	}
	need := &Card{Name: offer.Source, ManaCostString: offer.ManaCost, CMC: offer.Amount}
	return canPayColoredCost(AvailableResponseManaEstimate(gs, gs.Seats[seatIdx]), need, offer.Amount)
}

// unlessLifeAffordable: CR 119.4 — life can be paid only when the life
// total is at least the payment.
func unlessLifeAffordable(gs *GameState, seatIdx, life int) bool {
	if life <= 0 {
		return true
	}
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil {
		return false
	}
	return gs.Seats[seatIdx].Life >= life
}

// unlessOfferAffordable reports whether seat can pay the whole offer.
func unlessOfferAffordable(gs *GameState, seatIdx int, offer UnlessPayOffer) bool {
	if offer.EitherCost {
		return unlessManaAffordable(gs, seatIdx, offer) || unlessLifeAffordable(gs, seatIdx, offer.Life)
	}
	return unlessManaAffordable(gs, seatIdx, offer) && unlessLifeAffordable(gs, seatIdx, offer.Life)
}

// unlessOfferFree: nothing is asked.
func unlessOfferFree(offer UnlessPayOffer) bool {
	if offer.EitherCost {
		return offer.Amount <= 0 || offer.Life <= 0
	}
	return offer.Amount <= 0 && offer.Life <= 0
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
//
// Life counts as half a mana a point, and is never paid below 10.
func DefaultUnlessPayDecision(gs *GameState, seatIdx int, offer UnlessPayOffer) bool {
	if unlessOfferFree(offer) {
		return true
	}
	if !unlessOfferAffordable(gs, seatIdx, offer) {
		return false
	}
	value := unlessStakeValue(offer)
	manaOK := offer.Amount <= value && unlessManaAffordable(gs, seatIdx, offer)
	lifeOK := offer.Life <= 0 || (unlessLifeAffordable(gs, seatIdx, offer.Life) &&
		gs.Seats[seatIdx].Life-offer.Life >= 10 && (offer.Life+1)/2 <= value)
	if offer.EitherCost {
		return manaOK || (offer.Life > 0 && lifeOK)
	}
	return manaOK && lifeOK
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
	offer.Life = max(offer.Life, 0)
	if unlessOfferFree(offer) {
		return true
	}
	if gs == nil || payerSeat < 0 || payerSeat >= len(gs.Seats) {
		return false
	}
	seat := gs.Seats[payerSeat]
	if seat == nil || seat.Lost {
		return false
	}
	affordable := unlessOfferAffordable(gs, payerSeat, offer)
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
		paid = payUnlessOffer(gs, payerSeat, offer)
	}
	gs.LogEvent(Event{
		Kind:   "unless_pay_choice",
		Seat:   payerSeat,
		Target: offer.SourceSeat,
		Source: offer.Source,
		Amount: offer.Amount,
		Details: map[string]interface{}{
			"stake":      string(offer.Stake),
			"life":       offer.Life,
			"affordable": affordable,
			"chose_pay":  wants,
			"paid":       paid,
		},
	})
	return paid
}

// payUnlessOffer pays an accepted offer: the mana from floating mana then
// untapped sources, and the life (CR 119.4: paying life is losing it).
// An either-cost pays mana when it can, otherwise life.
func payUnlessOffer(gs *GameState, payerSeat int, offer UnlessPayOffer) bool {
	seat := gs.Seats[payerSeat]
	payMana := func() bool {
		if offer.Amount <= 0 {
			return true
		}
		if offer.ManaCost != "" && activationHasColoredPips(offer.ManaCost) {
			ok := FundAndPayManaCost(gs, seat, offer.ManaCost, "unless_cost", offer.Source)
			if ok {
				gs.Legality.NoteManaSpend(payerSeat, offer.Amount)
			}
			return ok
		}
		ok := false
		if seat.ManaPool >= offer.Amount {
			ok = PayGenericCost(gs, seat, offer.Amount, "ability", "unless_cost", offer.Source)
		}
		if !ok {
			ok = FundAndPayGenericCost(gs, seat, offer.Amount, "unless_cost", offer.Source)
		}
		if ok {
			gs.Legality.NoteManaSpend(payerSeat, offer.Amount) // aux payment, not a spell cost
		}
		return ok
	}
	payLife := func() bool {
		if offer.Life <= 0 {
			return true
		}
		if !unlessLifeAffordable(gs, payerSeat, offer.Life) {
			return false
		}
		LoseLife(gs, payerSeat, offer.Life, offer.Source)
		return true
	}
	if offer.EitherCost {
		if offer.Amount > 0 && unlessManaAffordable(gs, payerSeat, offer) && payMana() {
			return true
		}
		return offer.Life > 0 && payLife()
	}
	if offer.Life > 0 && !unlessLifeAffordable(gs, payerSeat, offer.Life) {
		return false
	}
	return payMana() && payLife()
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
