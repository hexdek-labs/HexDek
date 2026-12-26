package gameengine

import (
	"regexp"
	"strconv"
	"strings"
)

// condition_text_or_counters.go — two raw intervening-"if" shapes that
// came back condition_unrecognized, so the gated effect never happened:
//
//	"if you control another Wolf or Werewolf" (Packsong Pup; tape r12
//	g1105) and the colour pairs "if you control a white or blue
//	permanent" — reparseRawCondition refuses any text with " or " as a
//	possible compound clause.
//
//	"Then if it has three or more +1/+1 counters on it, sacrifice this
//	Aura" (the Ordeal cycle; tape r12 g1101 Ordeal of Thassa never drew
//	its two cards), "if it has four or more quest counters on it" and the
//	other counter thresholds. "It" on an Aura or Equipment is the object
//	it is attached to; otherwise the source.

var reControlOneOfTypes = regexp.MustCompile(`^you control (another|an?) ([a-z-]+(?: or (?:an? )?[a-z-]+)+)( permanent)?$`)

var reHasNOrMoreCounters = regexp.MustCompile(`^(it|this creature|this permanent|this artifact|this enchantment|~) has ([a-z0-9]+) or more ([a-z0-9+/-]+) counters on it$`)

// evalOrControlCondition answers "you control (a|another) X or Y".
func evalOrControlCondition(gs *GameState, src *Permanent, txt string) (holds, ok bool) {
	m := reControlOneOfTypes.FindStringSubmatch(txt)
	if m == nil || src == nil || src.Controller < 0 || src.Controller >= len(gs.Seats) || gs.Seats[src.Controller] == nil {
		return false, false
	}
	var words []string
	for _, w := range strings.Split(m[2], " or ") {
		w = strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(w), "an "), "a ")
		words = append(words, w)
	}
	colorsOnly := m[3] != ""
	for _, w := range words {
		if _, isColor := colorNames[w]; colorsOnly && !isColor {
			return false, false
		}
	}
	another := m[1] == "another"
	for _, p := range gs.Seats[src.Controller].Battlefield {
		if p == nil || p.Card == nil || p.PhasedOut || (another && p == src) {
			continue
		}
		for _, w := range words {
			if code, isColor := colorNames[w]; isColor && colorsOnly {
				for _, c := range p.Card.Colors {
					if c == code {
						return true, true
					}
				}
				continue
			}
			if matchesControlFilter(p, w) {
				return true, true
			}
		}
	}
	return false, true
}

// evalCountersOnCondition answers "it has N or more <kind> counters on it".
func evalCountersOnCondition(src *Permanent, txt string) (holds, ok bool) {
	m := reHasNOrMoreCounters.FindStringSubmatch(txt)
	if m == nil || src == nil {
		return false, false
	}
	n, ok := englishNumberWords[m[2]]
	if !ok {
		v, err := strconv.Atoi(m[2])
		if err != nil {
			return false, false
		}
		n = v
	}
	obj := src
	if m[1] == "it" && src.AttachedTo != nil && !src.IsCreature() {
		obj = src.AttachedTo
	}
	return obj.Counters[m[3]] >= n, true
}
