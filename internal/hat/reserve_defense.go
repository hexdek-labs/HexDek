package hat

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// reserve_defense.go — keep the answer to a lethal attack, and its mana.
//
// MAS decision boards live-keep-fog-mana / live-fog-and-cultivate: at 10
// life facing two Craw Wurms with Fog and Cultivate in hand, the player
// cast Cultivate with the mana Fog needed (and sometimes Fog itself, in its
// own turn, where it does nothing). While the worst opponent's attack would
// be lethal through our blockers, a card that answers the whole attack
// (isCombatSaver) stays in hand for the opponent's combat
// (combat_defense.go), and no other spell spends the mana it needs.

// isCombatSaver: the card answers a whole attack — Fog, protection for the
// player or its permanents phasing out, or every attacker returned.
func isCombatSaver(c *gameengine.Card) bool {
	if c == nil {
		return false
	}
	ot := gameengine.OracleTextLower(c)
	for _, f := range []string{"prevent all combat damage", "protection from everything", "phase out",
		"your life total can't change", "protection_from_everything", "phase_out", "life_locked",
		"return all attacking creatures"} {
		if strings.Contains(ot, f) {
			return true
		}
	}
	return false
}

// heldCombatSaver is the cheapest combat saver in hand while the worst
// single opponent's attack would be lethal through our untapped creatures.
func heldCombatSaver(gs *gameengine.GameState, seatIdx int) (*gameengine.Card, int) {
	seat := gs.Seats[seatIdx]
	var best *gameengine.Card
	bestCost := 0
	for _, c := range seat.Hand {
		if isCombatSaver(c) {
			if cost := gameengine.CalculateTotalCost(gs, c, seatIdx); best == nil || cost < bestCost {
				best, bestCost = c, cost
			}
		}
	}
	if best == nil {
		return nil, 0
	}
	var home []*gameengine.Permanent
	for _, p := range seat.Battlefield {
		if p != nil && p.IsCreature() && !p.Tapped {
			home = append(home, p)
		}
	}
	if counterattackDamage(gs, seatIdx, home) < seat.Life {
		return nil, 0
	}
	return best, bestCost
}

// spendsTheSaversMana: casting c now leaves the held combat saver unpaid,
// or c is a combat saver itself (it does its work in the opponent's
// combat, not in our main phase).
func spendsTheSaversMana(gs *gameengine.GameState, seatIdx int, c *gameengine.Card, saver *gameengine.Card, saverCost int) bool {
	if saver == nil {
		return false
	}
	if isCombatSaver(c) {
		return true
	}
	return gameengine.AvailableManaEstimate(gs, gs.Seats[seatIdx])-gameengine.CalculateTotalCost(gs, c, seatIdx) < saverCost
}

var drawCardsRE = regexp.MustCompile(`(?:^|[.;] |you )draws? (\d+|two|three|four|five|six|seven) cards`)

// drawsPastTheLibrary: a fixed "draw N cards" for the caster with more
// cards than its library holds, when an empty library doesn't win
// (MAS decision board live-two-cards-left: Harmonize with two cards left).
func drawsPastTheLibrary(gs *gameengine.GameState, seatIdx int, c *gameengine.Card) bool {
	m := drawCardsRE.FindStringSubmatch(gameengine.OracleTextLower(c))
	if m == nil {
		return false
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		n = smallNumber[m[1]]
	}
	return n > len(gs.Seats[seatIdx].Library) && !gameengine.EmptyLibraryWinAvailable(gs, seatIdx)
}
