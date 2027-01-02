package tournament

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// lethal_first.go — a lethal X spell goes before the commander.
//
// runMainPhase casts the commander before the Hat's cast loop, so the mana
// that would have made an X spell lethal went to the commander first (MAS
// decision board win-drain: Yargle, 5 mana, then Exsanguinate for X = 5
// with every opponent on 7 life or less). When the hand holds an X spell
// that hits every opponent and the mana makes it lethal to all of them,
// the commander waits for the post-loop retry.

var eachOpponentXRE = regexp.MustCompile(`(each opponent loses x life|x damage to each (opponent|player)|deals x damage to each|each player loses x life)`)

// lethalXSpellInHand: seatIdx holds an X spell that hits every opponent for
// X, and the mana it can make now pays X at least every living opponent's
// life (for one that also hits its caster, X below the caster's life).
func lethalXSpellInHand(gs *gameengine.GameState, seatIdx int) bool {
	seat := gs.Seats[seatIdx]
	avail := gameengine.AvailableManaEstimate(gs, seat)
	for _, c := range seat.Hand {
		if c == nil || !gameengine.ManaCostContainsX(c) {
			continue
		}
		ot := gameengine.OracleTextLower(c)
		if !eachOpponentXRE.MatchString(ot) {
			continue
		}
		xs := strings.Count(strings.ToUpper(c.ManaCostString), "{X}")
		if xs < 1 {
			xs = 1
		}
		x := (avail - gameengine.CalculateTotalCost(gs, c, seatIdx)) / xs
		if x <= 0 {
			continue
		}
		hitsSelf := strings.Contains(ot, "each player")
		if hitsSelf && x >= seat.Life {
			continue
		}
		lethal := true
		for _, o := range gs.LivingOpponents(seatIdx) {
			if gs.Seats[o].Life > x {
				lethal = false
				break
			}
		}
		if lethal && len(gs.LivingOpponents(seatIdx)) > 0 {
			return true
		}
	}
	return false
}
