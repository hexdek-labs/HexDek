package gameengine

import "github.com/hexdek/hexdek/internal/gameast"

// residual_return_it_battlefield.go — "return it to the battlefield
// [tapped] under its owner's control [with a <kind> counter on it]": the
// dies trigger Feign Death, Supernatural Stamina, Undying Malice, Abnormal
// Endurance, Infuse with Vitality, Return to Action grant, Luminous
// Broodmoth's flying counter, Thunderbolts Conspiracy's finality counter.
// "It" is the card the trigger's source was (a self dies trigger resolves
// with a stand-in for the creature, whose card is now in its owner's
// graveyard), or for an observer ("whenever a creature you control
// dies") the card of the creature the trigger is about.
//
// The arm used to resolve an empty Reanimate, which returned the first
// card of the controller's graveyard (any card) and ignored "tapped" and
// the counter; the tapped form did not match at all.

func resolveReturnItToBattlefield(gs *GameState, src *Permanent, tapped, ownersControl bool, counter string) bool {
	if gs == nil || src == nil {
		return false
	}
	inGraveyard := func(c *Card) bool {
		return c != nil && c.Owner >= 0 && c.Owner < len(gs.Seats) && gs.Seats[c.Owner] != nil && cardInGraveyard(gs.Seats[c.Owner], c)
	}
	c := src.Card
	if !inGraveyard(c) {
		c = nil
		if ep := eventObjectOther(gs, src); ep != nil && inGraveyard(ep.Card) {
			c = ep.Card
		}
	}
	owner := -1
	if c != nil {
		owner = c.Owner
	}
	if owner < 0 {
		// Not the source's own card: the previous behaviour (the first
		// matching card of the controller's graveyard).
		e := &gameast.Reanimate{}
		if tapped {
			e.Destination = "battlefield_tapped"
		}
		ResolveEffect(gs, src, e)
		return true
	}
	seat := src.Controller
	if ownersControl {
		seat = owner
	}
	if !reanimateFrom(gs, src, owner, seat, c, tapped) {
		reportEffectOutcome(gs, false)
		return true
	}
	if counter != "" {
		// Placed right after it arrives (simplification: an enter
		// trigger that reads its power has already seen it without).
		for _, p := range gs.Seats[seat].Battlefield {
			if p != nil && p.Card == c {
				PutCountersTriggered(gs, p, counter, 1, src)
				break
			}
		}
	}
	reportEffectOutcome(gs, true)
	return true
}
