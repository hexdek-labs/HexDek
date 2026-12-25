package gameengine

import (
	"regexp"
	"strings"
)

// residual_that_player_discards_and.go — "Whenever this creature deals
// combat damage to a player, that player discards a card and you create a
// tapped 2/2 black Zombie creature token." (Liliana's Reaver; tape r6 g503
// #1902). The compound effect exported as one parsed_effect_residual and
// resolved doing nothing.
//
// "That player" is the player the triggering event names (the dispatcher
// records it on the stack item, trigger_event_ctx.go). The second clause
// goes back through the residual resolver, whose token arm handles "create
// a tapped 2/2 black Zombie creature token".

var reResThatPlayerDiscardsAnd = regexp.MustCompile(`^that player discards (a|an|one|two|three|\d+) cards? and you (create .+)$`)

func resolveThatPlayerDiscardsAndResidual(gs *GameState, src *Permanent, raw string) bool {
	m := reResThatPlayerDiscardsAnd.FindStringSubmatch(strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), "."))
	if m == nil {
		return false
	}
	seat, _, ok := resolvingTriggerEvent(gs)
	if !ok || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	n, ok := chooseCountWord(strings.Replace(m[1], "an", "a", 1))
	if !ok {
		return false
	}
	DiscardN(gs, seat, n, "")
	resolveResidualByText(gs, src, m[2])
	return true
}
