package gameengine

import (
	"regexp"
	"strings"
)

// unless_pay_per_creature.go — "At the beginning of each player's upkeep,
// that player may choose any number of tapped <kind> creatures they
// control and pay {N} for each creature chosen this way. If the player
// does, untap those creatures." (Mudslide, Magnetic Mountain, Dream
// Tides, Thelon's Curse). Each eligible creature is its own offer through
// the shared unless-pay decision (unless_pay_offer.go); a paid creature
// untaps.

var rePayPerTappedCreature = regexp.MustCompile(`^(?:that player|they) may choose any number of tapped (?:([a-z]+) )?creatures(?: (without flying))? they control and pay ((?:\{[0-9wubrgc]\})+) for each creature chosen this way$`)

func resolvePayPerTappedCreature(gs *GameState, src *Permanent, low string) bool {
	m := rePayPerTappedCreature.FindStringSubmatch(low)
	if m == nil {
		return false
	}
	payer, ok := thatPlayerEventSeat(gs)
	if !ok {
		return false
	}
	adj, withoutFlying, cost := m[1], m[2] != "", m[3]
	offer := UnlessPayOffer{Source: sourceName(src), SourceSeat: controllerSeat(src), Stake: StakeForgoBenefit,
		Effect: "untap that creature", Amount: cmcFromManaCostString(cost)}
	if activationHasColoredPips(cost) {
		offer.ManaCost = strings.ToUpper(cost)
	}
	untapped := 0
	for _, p := range append([]*Permanent(nil), gs.Seats[payer].Battlefield...) {
		if p == nil || !p.Tapped || p.PhasedOut || !p.IsCreature() {
			continue
		}
		if withoutFlying && p.HasKeyword("flying") {
			continue
		}
		if adj != "" && !gyAdjMatches(gs, p, adj) {
			continue
		}
		if OfferUnlessPayment(gs, payer, offer) {
			p.Tapped = false
			untapped++
			gs.LogEvent(Event{Kind: "untap", Seat: payer, Source: sourceName(src),
				Details: map[string]interface{}{"target_card": p.Card.DisplayName(), "paid": offer.Amount}})
		}
	}
	// The creatures are untapped here; the "if the player does, untap
	// those creatures" sentence after it has nothing left to do.
	reportEffectOutcome(gs, false)
	return true
}
