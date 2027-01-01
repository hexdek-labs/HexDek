package gameengine

import (
	"regexp"
	"strconv"
	"strings"
)

// for_each_unless_rider.go — "For each <thing>, <effect> unless <someone>
// pays <cost>" spells, which the exporter files as a for_each_rider that
// only logged (the spell did nothing):
//
//	Killing Wave      "For each creature, its controller sacrifices it
//	                   unless they pay X life."
//	Fade Away         "For each creature, its controller sacrifices a
//	                   permanent of their choice unless they pay {1}."
//	Cut the Tethers   "For each Spirit, return it to its owner's hand
//	                   unless that player pays {3}."
//	Cleansing         "For each land, destroy that land unless any player
//	                   pays 1 life."
//	Whirlwind Denial  "For each spell and ability your opponents control,
//	                   counter it unless its controller pays {4}."
//
// Each element's controller (or, for "any player", each player after the
// caster) is offered the cost through the shared unless-pay decision
// (unless_pay_offer.go); unpaid, the effect happens to that element.

var reForEachUnless = regexp.MustCompile(`^(.+?) unless (?:they|that player|its controller|any player) pays? (?:\{(\d+|x)\}|(\d+|x) life)$`)

func resolveForEachUnlessRider(gs *GameState, src *Permanent, set, raw string) bool {
	set = strings.ToLower(strings.TrimSpace(set))
	low := strings.TrimRight(strings.ToLower(strings.TrimSpace(raw)), ". ")
	m := reForEachUnless.FindStringSubmatch(low)
	if m == nil {
		return false
	}
	body := m[1]
	anyPlayer := strings.Contains(low, "unless any player")
	offer := UnlessPayOffer{Source: sourceName(src), SourceSeat: controllerSeat(src), Stake: StakeEffect, Effect: body}
	amount := func(s string) (int, bool) {
		if s == "x" {
			sp := currentResolvingSpell(gs, src)
			if sp == nil {
				return 0, false
			}
			return sp.ChosenX, true
		}
		n, err := strconv.Atoi(s)
		return n, err == nil
	}
	if m[2] != "" {
		n, ok := amount(m[2])
		if !ok {
			return false
		}
		offer.Amount = n
	} else {
		n, ok := amount(m[3])
		if !ok {
			return false
		}
		offer.Life = n
	}
	offerTo := func(owner int) bool {
		if anyPlayer {
			for _, s := range otherPlayersInTurnOrder(gs, controllerSeat(src)) {
				if OfferUnlessPayment(gs, s, offer) {
					return true
				}
			}
			return false
		}
		return OfferUnlessPayment(gs, owner, offer)
	}

	// Cards in a revealed hand: "Target player reveals their hand. For each
	// blue instant card revealed this way, that player discards that card
	// unless they pay 4 life" (Sirocco). The caster targets the opponent
	// holding the most such cards.
	if desc, ok := strings.CutSuffix(set, " card revealed this way"); ok {
		if body != "that player discards that card" {
			return false
		}
		matches := func(seat int) []*Card {
			var out []*Card
			for _, c := range gs.Seats[seat].Hand {
				if c != nil && handCardMatches(c, desc) {
					out = append(out, c)
				}
			}
			return out
		}
		target, best := -1, -1
		for _, s := range otherPlayersInTurnOrder(gs, controllerSeat(src)) {
			if n := len(matches(s)); n > best {
				target, best = s, n
			}
		}
		if target < 0 {
			return true
		}
		for _, c := range matches(target) {
			if !OfferUnlessPayment(gs, target, offer) {
				DiscardCard(gs, c, target)
			}
		}
		return true
	}

	// Stack objects: "each spell and ability your opponents control,
	// counter it".
	if set == "spell and ability your opponents control" {
		if body != "counter it" {
			return false
		}
		for _, it := range append([]*StackItem(nil), gs.Stack...) {
			if it == nil || it.Countered || it.Controller == controllerSeat(src) {
				continue
			}
			offer.Stake, offer.Spell = StakeCounterSpell, it
			if !OfferUnlessPayment(gs, it.Controller, offer) {
				it.Countered = true
				gs.LogEvent(Event{Kind: "counter_spell", Source: sourceName(src), Target: it.Controller,
					Details: map[string]interface{}{"target_id": it.ID, "mode": "for_each_unless"}})
			}
		}
		return true
	}

	match := func(p *Permanent) bool {
		switch set {
		case "creature":
			return p.IsCreature()
		case "land":
			return p.IsLand()
		case "artifact":
			return cardHasType(p.Card, "artifact")
		case "enchantment":
			return cardHasType(p.Card, "enchantment")
		}
		if len(strings.Fields(set)) == 1 {
			return permHasSubtype(p, set) // "Spirit"
		}
		return false
	}
	act := func(p *Permanent) {
		switch body {
		case "its controller sacrifices it":
			SacrificePermanent(gs, p, sourceName(src))
		case "destroy that land", "destroy it", "destroy that creature":
			DestroyPermanent(gs, p, src)
		case "return it to its owner's hand":
			BouncePermanent(gs, p, src, "hand")
		case "its controller sacrifices a permanent of their choice":
			var mine []*Permanent
			for _, q := range gs.Seats[p.Controller].Battlefield {
				if q != nil && !q.PhasedOut {
					mine = append(mine, q)
				}
			}
			if v := ChooseForcedSacrifice(gs, p.Controller, mine, sourceName(src)); v != nil {
				SacrificePermanent(gs, v, sourceName(src))
			}
		}
	}
	switch body {
	case "its controller sacrifices it", "destroy that land", "destroy it", "destroy that creature",
		"return it to its owner's hand", "its controller sacrifices a permanent of their choice":
	default:
		return false
	}
	// The elements are those on the battlefield as the sentence starts.
	var elems []*Permanent
	for _, seat := range APNAPOrder(gs) {
		for _, p := range gs.Seats[seat].Battlefield {
			if p != nil && !p.PhasedOut && match(p) {
				elems = append(elems, p)
			}
		}
	}
	for _, p := range elems {
		if !permanentOnBattlefield(gs, p) {
			continue
		}
		if offerTo(p.Controller) {
			continue
		}
		act(p)
	}
	return true
}

// handCardMatches reads "blue instant" / "creature" / "nonland" against a
// card in hand: colour words and card types, all required.
func handCardMatches(c *Card, desc string) bool {
	for _, w := range strings.Fields(desc) {
		if letter, ok := gyColorLetters[w]; ok {
			if _, has := cardColors(c)[letter]; !has {
				return false
			}
			continue
		}
		if neg, ok := strings.CutPrefix(w, "non"); ok && neg != "" {
			if cardHasType(c, neg) {
				return false
			}
			continue
		}
		if !cardHasType(c, w) {
			return false
		}
	}
	return true
}
