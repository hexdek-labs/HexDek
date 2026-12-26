package gameengine

import (
	"regexp"
	"strings"
)

// residual_two_players_draw.go — "Two target players each draw a card"
// (Gleaming Splendor's activated ability, Huddle Up, Donatello's Science
// Lesson). The sentence exported as parsed_effect_residual and nothing
// matched it, so nobody drew (tape r12 g1106 #153, about 15 activations).
//
// The controller picks itself and an opponent: the controller wants the
// card, and an opponent's draw is what Gleaming Splendor's Treasure
// trigger counts. With no opponent left, two different targets are not
// available and only the controller draws.

var reTwoTargetPlayersDraw = regexp.MustCompile(`^two target players each draw (a|one|two|three) cards?$`)

func resolveTwoTargetPlayersDrawResidual(gs *GameState, src *Permanent, raw string) bool {
	m := reTwoTargetPlayersDraw.FindStringSubmatch(strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), "."))
	if m == nil {
		return false
	}
	n := englishNumberWords[m[1]]
	seat := controllerSeat(src)
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	DrawN(gs, seat, n, src)
	if opps := gs.LivingOpponents(seat); len(opps) > 0 {
		DrawN(gs, opps[0], n, src)
	}
	return true
}
