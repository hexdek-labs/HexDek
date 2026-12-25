package gameengine

import (
	"strings"
)

// residual_opponent_creates.go — "target opponent creates a tapped
// Treasure token" (Generous Plunderer's reflexive upkeep trigger; tape r7
// g602). The sentence exports as a parsed_effect_residual, so the
// opponent never got the token. About a dozen cards hand an opponent
// tokens this way (Hippos, Goats, Dogs, Knights, Treasures, ...).
//
// The token is a gift, so the opponent chosen is the one with the fewest
// permanents. The rest of the sentence ("creates <tokens>") runs through
// the residual token grammar as that player's.

func resolveTargetOpponentCreatesResidual(gs *GameState, src *Permanent, raw string) bool {
	txt := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), ".")
	rest, ok := strings.CutPrefix(txt, "target opponent creates ")
	if !ok || rest == "" || strings.Contains(rest, "where x is") {
		return false
	}
	seat := controllerSeat(src)
	opp := -1
	for _, o := range gs.LivingOpponents(seat) {
		if opp < 0 || len(gs.Seats[o].Battlefield) < len(gs.Seats[opp].Battlefield) {
			opp = o
		}
	}
	if opp < 0 {
		return true // the sentence is understood; there is no opponent
	}
	proxy := &Permanent{Controller: opp, Owner: opp, Flags: map[string]int{}, Counters: map[string]int{}}
	if src != nil {
		proxy.Card = src.Card
	}
	return resolveTokensResidual(gs, proxy, "create "+rest)
}
