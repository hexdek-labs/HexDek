package gameengine

import "github.com/hexdek/hexdek/internal/gameast"

// cast_now.go — entry points for a Hat or turn driver that wants to cast or
// activate something at a moment of its own choosing.

// AttackTax is what defendingSeat's Propaganda-style permanents charge per
// attacker.
func AttackTax(gs *GameState, defendingSeat int) int { return propagandaTaxFor(gs, defendingSeat) }

// CastInstantNow casts an instant or flash card from seat's hand with an empty
// stack, tapping untapped sources for it, and resolves it. Combat has no such
// window for the AI players otherwise.
func CastInstantNow(gs *GameState, seatIdx int, card *Card, targets []Target) bool {
	seat := gs.Seats[seatIdx]
	cost := CalculateTotalCost(gs, card, seatIdx)
	if OppRestrictsDefenderToSorcerySpeed(gs, seatIdx) || !canPayColoredCost(AvailableResponseManaEstimate(gs, seat), card, cost) {
		return false
	}
	tapLandsForColoredPips(gs, seat, card.ManaCostString)
	if !fundResponseMana(gs, seat, cost, card, &responseManaTrace{}) {
		return false
	}
	if err := CastSpell(gs, seatIdx, card, targets); err != nil {
		gs.LogEvent(Event{Kind: "cast_failed", Seat: seatIdx, Source: card.DisplayName(), Details: map[string]interface{}{"reason": err.Error()}})
		return false
	}
	DrainStack(gs)
	return true
}

// ActivateNow uses an ability of p, tapping seat's other sources for mana.
func ActivateNow(gs *GameState, seatIdx int, p *Permanent, ability, mana int) bool {
	seat := gs.Seats[seatIdx]
	if p.Tapped {
		return false
	}
	p.Tapped = true // not a source for its own cost
	ok := AvailableManaEstimate(gs, seat) >= mana && fundResponseMana(gs, seat, mana, nil, &responseManaTrace{})
	p.Tapped = false
	if !ok || ActivateAbility(gs, seatIdx, p, ability, nil) != nil {
		return false
	}
	DrainStack(gs)
	return true
}

// AbilityManaValue is the total mana in an activated ability's cost.
func AbilityManaValue(p *Permanent, ability int) int {
	if p == nil || p.Card == nil || p.Card.AST == nil || ability >= len(p.Card.AST.Abilities) {
		return 0
	}
	a, ok := p.Card.AST.Abilities[ability].(*gameast.Activated)
	if !ok {
		return 0
	}
	return cmcFromManaCostString(activationManaString(a.Cost.Mana))
}

// ManaStringCMC is the mana value of a cost string such as "{1}{G}".
func ManaStringCMC(cost string) int { return cmcFromManaCostString(cost) }
