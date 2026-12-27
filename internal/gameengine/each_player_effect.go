package gameengine

import (
	"regexp"
	"strconv"
	"strings"
)

// each_player_effect.go — who and how much for the generic
// `each_player_effect` draw / discard / lose-life / gain-life arm.
//
// The arm used to loop over EVERY seat whatever the subject, and always
// for 1: Ravenous Amulet's "Each opponent loses life equal to the number
// of soul counters on this artifact" made all four players, its
// controller included, lose 1 with 0 or 3 counters on it (tape r3 g202
// #604-#607); "each other player loses 2 life" cost everyone 1. Of the
// 104 each_player_effect rows in the 2026-10 export, 45 start "each
// opponent" and 10 "each other player".
//
// eachPlayerScope reads the subject. A qualified subject ("each player
// who …", "each opponent with no cards in hand …", "each opponent dealt
// combat damage …") picks players the text names by a condition this arm
// cannot evaluate, so it reports ok=false and the caller logs a gap
// instead of applying the effect to everyone.

// eachPlayerOwnLifeLostRE: "loses life equal to the life that player lost
// this turn" — the amount is each affected player's own loss this turn.
var eachPlayerOwnLifeLostRE = regexp.MustCompile(`equal to the (?:amount of )?life (?:that player|they) (?:has |have )?lost this turn`)

var reEachPlayerSubject = regexp.MustCompile(`^each (opponent|other player|player)\b\s*(\S*)`)

// eachPlayerQualifiers are words that turn "each player" into a filtered
// subject rather than starting the predicate.
var eachPlayerQualifiers = map[string]bool{
	"who": true, "with": true, "that": true, "whose": true, "dealt": true,
	"on": true, "of": true, "in": true, "without": true, "attacked": true,
}

// eachPlayerScope returns the seats the subject of raw names, relative to
// controller. ok=false: not an "each …" subject this arm understands.
func eachPlayerScope(gs *GameState, controller int, raw string) ([]int, bool) {
	m := reEachPlayerSubject.FindStringSubmatch(raw)
	if m == nil {
		return nil, false
	}
	if eachPlayerQualifiers[m[2]] {
		return nil, false
	}
	scope := m[1]
	var seats []int
	for i, s := range gs.Seats {
		if s == nil || s.Lost || s.LeftGame {
			continue
		}
		if scope != "player" && i == controller {
			continue
		}
		seats = append(seats, i)
	}
	return seats, true
}

var (
	reEachDrawN    = regexp.MustCompile(`\bdraws? (a|an|one|two|three|four|five|six|seven|\d+) cards?\b`)
	reEachDiscardN = regexp.MustCompile(`\bdiscards? (a|an|one|two|three|four|five|six|seven|\d+) cards?\b`)
	reEachLoseN    = regexp.MustCompile(`\bloses? (one|two|three|four|five|six|seven|eight|nine|ten|\d+) life\b`)
	reEachGainN    = regexp.MustCompile(`\bgains? (one|two|three|four|five|six|seven|eight|nine|ten|\d+) life\b`)
	// "loses life equal to the number of <kind> counters on this <type>"
	// (Ravenous Amulet) / "on ~".
	reEachLoseSelfCounters = regexp.MustCompile(`\bloses? life equal to the number of ([a-z0-9+/-]+) counters on (?:this [a-z]+|~)\b`)
)

func eachPlayerCount(s string) (int, bool) {
	switch s {
	case "a", "an":
		return 1, true
	}
	if n, err := strconv.Atoi(s); err == nil {
		return n, true
	}
	return wordToInt(s)
}

// eachPlayerAmount returns how many cards / how much life the predicate
// names for the given action. ok=false: an amount this arm can't compute
// ("equal to …", "x life, where x is …", "their hand").
func eachPlayerAmount(src *Permanent, raw, action string) (int, bool) {
	var re *regexp.Regexp
	switch action {
	case "draw":
		re = reEachDrawN
	case "discard":
		re = reEachDiscardN
	case "lose":
		if m := reEachLoseSelfCounters.FindStringSubmatch(raw); m != nil {
			if src == nil || src.Counters == nil {
				return 0, true
			}
			return src.Counters[m[1]], true
		}
		re = reEachLoseN
	case "gain":
		re = reEachGainN
	}
	if re == nil {
		return 0, false
	}
	m := re.FindStringSubmatch(raw)
	if m == nil {
		return 0, false
	}
	return eachPlayerCount(m[1])
}

// eachPlayerAction picks the first of draw / discard / lose life / gain
// life that the text names ("" when none does).
func eachPlayerAction(raw string) string {
	best, bestAt := "", -1
	consider := func(action string, at int) {
		if at >= 0 && (bestAt < 0 || at < bestAt) {
			best, bestAt = action, at
		}
	}
	consider("draw", strings.Index(raw, "draw"))
	consider("discard", strings.Index(raw, "discard"))
	if strings.Contains(raw, "life") {
		consider("lose", strings.Index(raw, "lose"))
		consider("gain", strings.Index(raw, "gain"))
	}
	return best
}
