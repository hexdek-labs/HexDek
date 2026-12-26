package gameengine

import (
	"regexp"
	"sort"
	"strings"
)

// residual_free_cast_hand.go — "[draw a card, then] you may cast a spell
// from your hand with mana value less than or equal to that damage without
// paying its mana cost" (Buster Sword; the instant/sorcery variants on
// combat-damage triggers). The sentence exported as parsed_effect_residual
// and nothing matched it, so the trigger did nothing: no card drawn, no
// cast offered (tape r11 g1002 #920, #1361).
//
// "That damage" is the resolving trigger's event amount. The free cast is
// an alternative cost of {0} (cost increases still apply, CR 118.9d) paid
// through CastFromZone from the hand; it happens during the trigger's
// resolution (CR 608.2g).

var reResidualFreeCastHand = regexp.MustCompile(
	`^(draw a card, then )?you may cast an? (spell|instant or sorcery spell|sorcery spell|instant spell|creature spell|noncreature spell) from your hand with mana value less than or equal to that damage without paying its mana cost$`)

func resolveFreeCastFromHandResidual(gs *GameState, src *Permanent, raw string) bool {
	s := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), ".")
	m := reResidualFreeCastHand.FindStringSubmatch(s)
	if m == nil {
		return false
	}
	_, amount, ok := resolvingTriggerEvent(gs)
	if !ok {
		return false
	}
	seat := controllerSeat(src)
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	if m[1] != "" {
		DrawN(gs, seat, 1, src)
	}
	castFreeFromHandUpTo(gs, src, seat, amount, m[2])
	return true
}

// castFreeFromHandUpTo casts the highest-mana-value qualifying spell in
// seat's hand with mana value <= maxMV for free. Lands are not spells. A
// candidate that cannot be cast (no legal target, ...) is skipped.
func castFreeFromHandUpTo(gs *GameState, src *Permanent, seat, maxMV int, kind string) bool {
	hand := gs.Seats[seat].Hand
	var cands []*Card
	for _, c := range hand {
		if c == nil || cardHasType(c, "land") || manaCostOf(c) > maxMV {
			continue
		}
		if !freeCastKindMatches(c, kind) {
			continue
		}
		cands = append(cands, c)
	}
	sort.SliceStable(cands, func(i, j int) bool { return manaCostOf(cands[i]) > manaCostOf(cands[j]) })
	for _, c := range cands {
		perm := &ZoneCastPermission{
			Zone:              ZoneHand,
			Keyword:           "free_cast",
			ManaCost:          0,
			RequireController: seat,
			SourceName:        sourceName(src),
		}
		if _, err := CastFromZone(gs, seat, c, ZoneHand, perm, nil); err == nil {
			gs.LogEvent(Event{
				Kind:   "free_cast_from_hand",
				Seat:   seat,
				Source: sourceName(src),
				Amount: maxMV,
				Details: map[string]interface{}{
					"card": c.DisplayName(),
					"rule": "118.9d",
				},
			})
			return true
		}
	}
	return false
}

func freeCastKindMatches(c *Card, kind string) bool {
	switch kind {
	case "spell":
		return true
	case "instant or sorcery spell":
		return cardHasType(c, "instant") || cardHasType(c, "sorcery")
	case "sorcery spell":
		return cardHasType(c, "sorcery")
	case "instant spell":
		return cardHasType(c, "instant")
	case "creature spell":
		return cardHasType(c, "creature")
	case "noncreature spell":
		return !cardHasType(c, "creature")
	}
	return false
}
