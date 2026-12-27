package gameengine

// token_event_self.go — which tokens did the token-creation event now
// being processed make?
//
// The "if one or more [artifact] tokens would be created, instead create
// those tokens plus an additional X" replacements (Worldwalker Helm,
// Stridehangar Automaton, Peregrin Took) run as token_created state hooks.
// A replacement effect has to exist before the event it modifies, so a
// token copy of one of those permanents must not apply to the event that
// created it. It did: Mechanized Production on Worldwalker Helm made a
// Helm token each upkeep, and the new Helm added a Map to its own creation
// (tape r16 g1504: 1, 2 and 3 Helms made 2, 3 and 4 Maps, 9 instead of 6,
// and Mechanized Production won on the wrong turn).
//
// Every token mint goes through MintTokenInstanceID, which notes the card
// here. A new event (FireCreateTokenEventKind) starts a fresh list, and the
// outermost token_created dispatch clears it when it is done.

const maxTokenEventCards = 256

func noteTokenEventCard(gs *GameState, c *Card) {
	if gs == nil || c == nil {
		return
	}
	if len(gs.tokenEventCards) >= maxTokenEventCards {
		gs.tokenEventCards = gs.tokenEventCards[len(gs.tokenEventCards)-maxTokenEventCards/2:]
	}
	gs.tokenEventCards = append(gs.tokenEventCards, c)
}

// beginTokenEvent starts a new token-creation event. Inside a token_created
// dispatch the list is kept: tokens a replacement adds (the Map, the
// Thopter) are part of the event being dispatched.
func beginTokenEvent(gs *GameState) {
	if gs == nil || gs.tokenCreatedFiringDepth > 0 {
		return
	}
	gs.tokenEventCards = gs.tokenEventCards[:0]
}

// TokenCreatedByCurrentEvent reports whether perm is a token the
// token-creation event now being dispatched (token_created) made.
func TokenCreatedByCurrentEvent(gs *GameState, perm *Permanent) bool {
	if gs == nil || perm == nil || perm.Card == nil || !perm.IsToken() {
		return false
	}
	for _, c := range gs.tokenEventCards {
		if c == perm.Card {
			return true
		}
	}
	return false
}
