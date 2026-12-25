package gameengine

// first_resolution_this_turn.go — "If this is the first time this ability
// has resolved this turn, ..." (Teething Wurmlet). The source remembers
// the turn its rider last resolved; a later resolution in the same turn
// is not the first. A new object (the creature left and came back) starts
// fresh, since its Flags are new.

const firstResolvedTurnFlag = "first_resolution_rider_turn"

func firstResolutionThisTurn(gs *GameState, src *Permanent) bool {
	if gs == nil || src == nil {
		return false
	}
	if src.Flags == nil {
		src.Flags = map[string]int{}
	}
	turn := gs.Turn + 1 // keep 0 meaning "never"
	if src.Flags[firstResolvedTurnFlag] == turn {
		return false
	}
	src.Flags[firstResolvedTurnFlag] = turn
	return true
}
