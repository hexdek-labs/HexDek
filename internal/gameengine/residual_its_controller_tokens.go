package gameengine

import (
	"regexp"
	"strings"
)

// residual_its_controller_tokens.go — "Its controller creates two Treasure
// tokens." after "Counter target noncreature spell." (An Offer You Can't
// Refuse; tape r6 g501/g506).
//
// The second sentence exports as a parsed_effect_residual and resolved
// doing nothing. "Its controller" is the controller of the spell the same
// resolution countered (recorded on the effect chain by
// ResolveCounterSpellGeneric). Nothing countered (the spell was out of
// reach, or paid for) means nothing to give, and the sentence does nothing.

var reResItsControllerPredefTokens = regexp.MustCompile(`^its controller creates (a|an|one|two|three|four|five|\d+) (treasure|food|clue|blood|map|junk|powerstone|gold) tokens?$`)

func resolveItsControllerTokensResidual(gs *GameState, src *Permanent, raw string) bool {
	m := reResItsControllerPredefTokens.FindStringSubmatch(strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), "."))
	if m == nil {
		return false
	}
	ch := currentChain(gs)
	if ch == nil || ch.counteredSeat == 0 {
		return true // the sentence is understood; there is no such controller
	}
	n, ok := residualCountWord(m[1])
	if !ok || n <= 0 {
		return false
	}
	mintResidualPredefined(gs, src, ch.counteredSeat-1, &residualTokenSpec{predefined: m[2]}, n)
	return true
}

func residualCountWord(w string) (int, bool) {
	switch w {
	case "a", "an", "one":
		return 1, true
	case "two":
		return 2, true
	case "three":
		return 3, true
	case "four":
		return 4, true
	case "five":
		return 5, true
	}
	n := 0
	for _, r := range w {
		if r < '0' || r > '9' {
			return 0, false
		}
		n = n*10 + int(r-'0')
	}
	return n, true
}
