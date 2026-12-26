package per_card

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Yawgmoth, Thran Physician has no per_card handler (#1372). The handler
// numbered his activated abilities from 0 while ActivateAbility passes the
// AST index ("Protection from Humans" is 0), so "Pay 1 life, Sacrifice
// another creature: ..." ran its proliferate branch, discarding a card and
// spending {B}{B} that weren't part of the cost, on top of the parsed
// effect. Both parsed abilities do exactly what is printed.

// yawgmothIsCommander reports whether p is one of its owner's commanders.
// Shared by the sacrifice-choice helpers of other handlers.
func yawgmothIsCommander(gs *gameengine.GameState, p *gameengine.Permanent) bool {
	if gs == nil || p == nil || p.Card == nil {
		return false
	}
	owner := p.Owner
	if owner < 0 || owner >= len(gs.Seats) || gs.Seats[owner] == nil {
		return false
	}
	want := strings.ToLower(p.Card.DisplayName())
	for _, name := range gs.Seats[owner].CommanderNames {
		if strings.ToLower(name) == want {
			return true
		}
	}
	return false
}
