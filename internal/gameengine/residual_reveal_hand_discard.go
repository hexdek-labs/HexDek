package gameengine

import (
	"regexp"
	"strings"
)

// residual_reveal_hand_discard.go — "Target opponent reveals their hand.
// You [may] choose a <kind> card from it. That player discards that card."
// (~90 cards: the Duress / Thoughtseize family's text form, and modes of
// modal spells: Extract the Truth, Collective Brutality, Dai Li
// Indoctrination, Kolaghan's Command's kin). As text the clause matched
// nothing and the mode did nothing. The caster picks the opponent (the one
// whose hand holds the most matching cards) and the most expensive
// matching card; "you may" with nothing matching does nothing.

var reResRevealHandDiscard = regexp.MustCompile(`^target (?:opponent|player) reveals (?:their|his or her) hand\. you (?:may )?choose (?:a|an) (.+?) card from it\. (?:that player|they) discards? (?:that|the chosen) card\.?$`)

var revealDiscardTypes = map[string]bool{
	"artifact": true, "creature": true, "enchantment": true, "land": true, "planeswalker": true,
	"instant": true, "sorcery": true, "battle": true,
}

// revealDiscardFilter reads "creature, enchantment, or planeswalker",
// "noncreature, nonland", "nonland permanent", "instant or sorcery".
func revealDiscardFilter(phrase string) (func(*Card) bool, bool) {
	p := strings.ReplaceAll(strings.ReplaceAll(phrase, ", or ", ","), " or ", ",")
	parts := strings.Split(p, ",")
	// "noncreature, nonland" is one conjunction of negations; a list of
	// plain types is an alternative.
	var alts []func(*Card) bool
	var negs []string
	for _, part := range parts {
		words := strings.Fields(part)
		if len(words) == 0 {
			continue
		}
		var want, not []string
		for _, w := range words {
			switch {
			case w == "permanent":
				want = append(want, "permanent")
			case revealDiscardTypes[w]:
				want = append(want, w)
			case strings.HasPrefix(w, "non") && revealDiscardTypes[strings.TrimPrefix(strings.TrimPrefix(w, "non"), "-")]:
				not = append(not, strings.TrimPrefix(strings.TrimPrefix(w, "non"), "-"))
			default:
				return nil, false
			}
		}
		if len(want) == 0 {
			negs = append(negs, not...)
			continue
		}
		w, n := want, not
		alts = append(alts, func(c *Card) bool {
			for _, t := range n {
				if cardHasType(c, t) {
					return false
				}
			}
			for _, t := range w {
				if t == "permanent" {
					if cardHasType(c, "instant") || cardHasType(c, "sorcery") {
						return false
					}
					continue
				}
				if !cardHasType(c, t) {
					return false
				}
			}
			return true
		})
	}
	return func(c *Card) bool {
		if c == nil {
			return false
		}
		for _, t := range negs {
			if cardHasType(c, t) {
				return false
			}
		}
		if len(alts) == 0 {
			return true
		}
		for _, a := range alts {
			if a(c) {
				return true
			}
		}
		return false
	}, true
}

func resolveRevealHandDiscardResidual(gs *GameState, src *Permanent, raw string) bool {
	m := reResRevealHandDiscard.FindStringSubmatch(strings.ToLower(strings.TrimSpace(raw)))
	if m == nil || gs == nil || src == nil {
		return false
	}
	match, ok := revealDiscardFilter(m[1])
	if !ok {
		return false
	}
	best, most := -1, -1
	for _, opp := range gs.Opponents(controllerSeat(src)) {
		n := 0
		for _, c := range gs.Seats[opp].Hand {
			if match(c) {
				n++
			}
		}
		if n > most {
			best, most = opp, n
		}
	}
	if best < 0 {
		return true
	}
	var pick *Card
	for _, c := range gs.Seats[best].Hand {
		if match(c) && (pick == nil || ManaCostOf(c) > ManaCostOf(pick)) {
			pick = c
		}
	}
	gs.LogEvent(Event{Kind: "reveal_hand", Seat: best, Source: sourceName(src),
		Details: map[string]interface{}{"cards": len(gs.Seats[best].Hand)}})
	if pick != nil {
		DiscardCard(gs, pick, best)
	}
	return true
}
