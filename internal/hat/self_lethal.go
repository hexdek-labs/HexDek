package hat

import (
	"regexp"
	"strconv"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// self_lethal.go — a spell whose own life loss kills its caster.
//
// MAS full games, self_kill: Vampiric Tutor ("you lose 2 life") cast at 2
// life or less, Deadpool, Trading Card ("at the beginning of your upkeep,
// you lose 3 life") cast at 3 or less, and the caster lost to its own card.
// A fixed "you lose N life" at least as large as the caster's life leaves
// the card out of the cast pool.

var selfLifeLossRE = regexp.MustCompile(`\byou lose (\d+|one|two|three|four|five|six|seven) life\b`)

var smallNumber = map[string]int{"one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7}

// selfLethalNow: c says "you lose N life" for a fixed N at least the
// caster's life.
func selfLethalNow(gs *gameengine.GameState, seatIdx int, c *gameengine.Card) bool {
	if c == nil || gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return false
	}
	life := gs.Seats[seatIdx].Life
	for _, m := range selfLifeLossRE.FindAllStringSubmatch(gameengine.OracleTextLower(c), -1) {
		n, err := strconv.Atoi(m[1])
		if err != nil {
			n = smallNumber[m[1]]
		}
		if n > 0 && n >= life {
			return true
		}
	}
	return false
}
