package gameengine

import (
	"regexp"
	"strconv"
	"strings"
)

// target_mv_tail.go — "If its mana value was N or less, <effect>." after a
// single-target removal spell (Seedship Impact, Tainted Treats, Raze to the
// Ground, Extinguish the Light, Perilous Voyage, Fading Hope, Consuming
// Ashes, Carnivorous Canopy, Serum Snare, Vindictive Triumph).
//
// The tail exported as if_intervening_tail with the condition as plain
// text, which spellTailEvaluable did not recognise, so the rider never
// resolved (tape r11 g1003 #318: Seedship Impact destroyed a Boros Signet
// and made no Lander). "Its" / "that permanent" is the spell's target; the
// mana value is its last-known value (the Card keeps its characteristics
// after it leaves the battlefield).

var targetMVTailRE = regexp.MustCompile(`^(?:its mana value was|that permanent's mana value was|it had mana value|that permanent had mana value) (\d+) or less$`)

// targetMVTailCondition reads N from a "its mana value was N or less"
// condition argument.
func targetMVTailCondition(arg interface{}) (int, bool) {
	s, ok := arg.(string)
	if !ok {
		return 0, false
	}
	m := targetMVTailRE.FindStringSubmatch(strings.ToLower(strings.TrimSpace(s)))
	if m == nil {
		return 0, false
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		return 0, false
	}
	return n, true
}

// targetMVTailAllows decides the condition against the resolving spell's
// first permanent or card target. Undecided when there is no such spell
// or target.
func targetMVTailAllows(gs *GameState, src *Permanent, n int) (allow, decided bool) {
	item := currentResolvingSpell(gs, src)
	if item == nil {
		return false, false
	}
	for _, t := range item.Targets {
		var c *Card
		switch {
		case t.Permanent != nil:
			c = t.Permanent.Card
		case t.Card != nil:
			c = t.Card
		}
		if c != nil {
			return c.EffectiveCMC() <= n, true
		}
	}
	return false, false
}
