package gameengine

import (
	"regexp"
	"strconv"
	"strings"
)

// self_block_filters.go — #1442: a creature's own qualified block
// restrictions.
//
//	"This creature can't be blocked by <blockers>."         (Bog Rats, Glinting Creeper, Argothian Sprite, Prehistoric Pet)
//	"This creature can't be blocked except by <blockers>."  (Signal Pest, Daggerback-style "except by black creatures")
//	"This creature can't be blocked by more than one creature."   (Norwood Riders)
//	"This creature can't be blocked except by N or more creatures." (Troll of Khazad-dûm)
//
// The exporter files these as block_restriction_power / _filter /
// _max_one / _min_blockers or restriction "unblockable" nodes, none of
// which anything read: Bog Rats was blocked by Walls. The wording is read
// back from the static's own text; a blocker phrase this doesn't
// recognise leaves the restriction off, as before.

// blockerPred reports whether blocker matches a blocker phrase, for
// attacker (some phrases compare the two: "creatures with greater power").
type blockerPred func(gs *GameState, attacker, blocker *Permanent) bool

var (
	reBlockMinCount   = regexp.MustCompile(`^can't be blocked except by (\w+) or more creatures$`)
	reBlockerStat     = regexp.MustCompile(`^creatures? with (power|toughness) (\d+) or (less|greater)$`)
	reBlockerKeywords = regexp.MustCompile(`^creatures? with ([a-z]+)(?: or ([a-z]+))?$`)
	reBlockerColor    = regexp.MustCompile(`^(white|blue|black|red|green) creatures?$`)
)

var blockerColorLetter = map[string]string{"white": "W", "blue": "U", "black": "B", "red": "R", "green": "G"}

var blockerKeywordWords = map[string]bool{
	"flying": true, "reach": true, "defender": true, "haste": true, "trample": true,
	"vigilance": true, "deathtouch": true, "lifelink": true, "menace": true,
	"horsemanship": true, "shadow": true, "first strike": true,
}

// parseBlockerPhrase turns a blocker phrase into a predicate. Alternatives
// joined by "or" / "and/or" match if any alternative does.
func parseBlockerPhrase(phrase string) (blockerPred, bool) {
	phrase = strings.TrimSpace(phrase)
	if phrase == "" {
		return nil, false
	}
	if m := reBlockerKeywords.FindStringSubmatch(phrase); m != nil && blockerKeywordWords[m[1]] && (m[2] == "" || blockerKeywordWords[m[2]]) {
		kws := []string{m[1]}
		if m[2] != "" {
			kws = append(kws, m[2])
		}
		return func(gs *GameState, _, b *Permanent) bool {
			for _, kw := range kws {
				if keywordActive(gs, b, kw) {
					return true
				}
			}
			return false
		}, true
	}
	if p, ok := parseBlockerAlternative(phrase); ok {
		return p, true // "creatures with power 2 or less" is one phrase
	}
	norm := strings.ReplaceAll(phrase, " and/or ", " or ")
	if strings.Contains(norm, " or ") {
		var preds []blockerPred
		for _, alt := range strings.Split(norm, " or ") {
			alt = strings.TrimSpace(alt)
			if _, isColor := blockerColorLetter[alt]; isColor {
				alt += " creatures" // "black and/or red creatures"
			}
			p, ok := parseBlockerAlternative(alt)
			if !ok {
				return nil, false
			}
			preds = append(preds, p)
		}
		return func(gs *GameState, a, b *Permanent) bool {
			for _, p := range preds {
				if p(gs, a, b) {
					return true
				}
			}
			return false
		}, true
	}
	return parseBlockerAlternative(norm)
}

func parseBlockerAlternative(phrase string) (blockerPred, bool) {
	if m := reBlockerStat.FindStringSubmatch(phrase); m != nil {
		n, _ := strconv.Atoi(m[2])
		power, less := m[1] == "power", m[3] == "less"
		return func(gs *GameState, _, b *Permanent) bool {
			v := gs.ToughnessOf(b)
			if power {
				v = gs.PowerOf(b)
			}
			if less {
				return v <= n
			}
			return v >= n
		}, true
	}
	if phrase == "creatures with greater power" {
		return func(gs *GameState, a, b *Permanent) bool { return gs.PowerOf(b) > gs.PowerOf(a) }, true
	}
	if m := reBlockerKeywords.FindStringSubmatch(phrase); m != nil && m[2] == "" && blockerKeywordWords[m[1]] {
		kw := m[1]
		return func(gs *GameState, _, b *Permanent) bool { return keywordActive(gs, b, kw) }, true
	}
	if m := reBlockerColor.FindStringSubmatch(phrase); m != nil {
		letter := blockerColorLetter[m[1]]
		return func(gs *GameState, _, b *Permanent) bool {
			for _, c := range GetEffectiveCharacteristics(gs, b).Colors {
				if strings.EqualFold(c, letter) {
					return true
				}
			}
			return false
		}, true
	}
	switch phrase {
	case "eldrazi scions", "eldrazi scion":
		// Kor Castigator (#1468).
		return func(gs *GameState, _, b *Permanent) bool { return groupCDHasSubtype(gs, b, "scion") }, true
	case "creatures the monarch controls":
		// Azure Fleet Admiral (#1468).
		return func(gs *GameState, _, b *Permanent) bool { return IsMonarch(gs, b.Controller) }, true
	case "creatures that don't have a name":
		// Pompous Gadabout (#1468): a face-down creature has no name.
		return func(_ *GameState, _, b *Permanent) bool { return IsFaceDown(b) || b.Card == nil || b.Card.Name == "" }, true
	case "enchanted creatures", "enchanted creature":
		// Temple Thief (#1468): an Aura is attached to it.
		return func(gs *GameState, _, b *Permanent) bool { return permanentIsEnchanted(gs, b) }, true
	case "artifact creatures", "artifact creature":
		return func(gs *GameState, _, b *Permanent) bool { return gs.HasTypeOf(b, "artifact") }, true
	case "enchantment creatures", "enchantment creature":
		return func(gs *GameState, _, b *Permanent) bool { return gs.HasTypeOf(b, "enchantment") }, true
	case "creature tokens", "tokens":
		return func(_ *GameState, _, b *Permanent) bool { return b.IsToken() }, true
	}
	// "walls", "knights", "non-wall creatures"
	neg := false
	word := phrase
	if w, ok := strings.CutPrefix(word, "non-"); ok {
		neg = true
		word = strings.TrimSuffix(strings.TrimSuffix(w, " creatures"), " creature")
	}
	if strings.Contains(word, " ") {
		return nil, false
	}
	if _, isColor := blockerColorLetter[word]; isColor {
		return nil, false
	}
	if word == "oxen" {
		word = "ox"
	}
	sub := attackerNoun(word)
	if sub == "" || sub == "?" {
		return nil, false
	}
	return func(gs *GameState, _, b *Permanent) bool {
		return groupCDHasSubtype(gs, b, sub) != neg
	}, true
}

// addQualifiedBlockRestriction records rest (the static's text after its
// subject) on out when it is a recognised qualified block restriction.
func addQualifiedBlockRestriction(out *selfCombatRestrictions, rest string) {
	switch {
	case rest == "can't be blocked by more than one creature":
		out.maxBlockers = 1
		return
	case reBlockMinCount.MatchString(rest):
		if n, ok := wordToInt(reBlockMinCount.FindStringSubmatch(rest)[1]); ok && n > 1 {
			out.minBlockers = n
		}
		return
	}
	if phrase, ok := strings.CutPrefix(rest, "can't be blocked except by "); ok {
		if p, ok := parseBlockerPhrase(phrase); ok {
			out.blockedOnlyBy = append(out.blockedOnlyBy, p)
		}
		return
	}
	if phrase, ok := strings.CutPrefix(rest, "can't be blocked by "); ok {
		// "... as long as defending player controls a snow land" (Arctic
		// Foxes, #1468): the restriction holds only against a blocker whose
		// controller controls such a permanent.
		var defCond func(*Permanent) bool
		if i := strings.Index(phrase, " as long as defending player controls "); i >= 0 {
			obj := phrase[i+len(" as long as defending player controls "):]
			phrase = phrase[:i]
			c, ok := blockDefenderControlsPred(obj)
			if !ok {
				return
			}
			defCond = c
		}
		if p, ok := parseBlockerPhrase(phrase); ok {
			if defCond != nil {
				inner := p
				p = func(gs *GameState, a, b *Permanent) bool {
					return inner(gs, a, b) && seatControlsMatching(gs, b.Controller, defCond)
				}
			}
			out.cantBeBlockedBy = append(out.cantBeBlockedBy, p)
		}
	}
}

// blockCountAllowed applies "by more than one creature" / "except by N or
// more creatures" to a whole block of n creatures.
func blockCountAllowed(r selfCombatRestrictions, n int) bool {
	if n == 0 {
		return true
	}
	if r.maxBlockers > 0 && n > r.maxBlockers {
		return false
	}
	return r.minBlockers == 0 || n >= r.minBlockers
}

// blockerAllowedBySelfRestrictions applies attacker's own per-blocker
// restrictions to one blocker.
func blockerAllowedBySelfRestrictions(gs *GameState, r selfCombatRestrictions, attacker, blocker *Permanent) bool {
	for _, p := range r.cantBeBlockedBy {
		if p(gs, attacker, blocker) {
			return false
		}
	}
	for _, p := range r.blockedOnlyBy {
		if !p(gs, attacker, blocker) {
			return false
		}
	}
	return true
}

// permanentIsEnchanted reports whether an Aura is attached to p.
func permanentIsEnchanted(gs *GameState, p *Permanent) bool {
	if gs == nil || p == nil {
		return false
	}
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, q := range s.Battlefield {
			if q != nil && q.AttachedTo == p && q.Card != nil && cardHasType(q.Card, "aura") {
				return true
			}
		}
	}
	return false
}

// blockDefenderControlsPred reads the object of "defending player
// controls <object>": "a snow land" plus everything
// parseDefenderControlsPhrase understands.
func blockDefenderControlsPred(obj string) (func(*Permanent) bool, bool) {
	obj = strings.TrimSpace(obj)
	if obj == "a snow land" {
		return func(q *Permanent) bool { return q.IsLand() && q.Card != nil && cardHasType(q.Card, "snow") }, true
	}
	return parseDefenderControlsPhrase(obj)
}

func seatControlsMatching(gs *GameState, seat int, pred func(*Permanent) bool) bool {
	if gs == nil || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	for _, q := range gs.Seats[seat].Battlefield {
		if q != nil && pred(q) {
			return true
		}
	}
	return false
}
