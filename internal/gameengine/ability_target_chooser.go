package gameengine

// AbilityTargetChooser is an optional Hat interface, like SacrificeChooser:
// which of the legal candidates should this ability of source target?
// ChooseTarget only sees the filter, not whose ability it is.
type AbilityTargetChooser interface {
	// ChooseAbilityTarget returns one of candidates, or nil to leave the
	// choice to the caller's default.
	ChooseAbilityTarget(gs *GameState, seatIdx int, source *Permanent, candidates []*Permanent) *Permanent
}

// ChooseAbilityTarget asks the seat's Hat, and returns def when it has no
// preference or names something that isn't a candidate.
func ChooseAbilityTarget(gs *GameState, seatIdx int, source *Permanent, candidates []*Permanent, def *Permanent) *Permanent {
	if c, ok := gs.Seats[seatIdx].Hat.(AbilityTargetChooser); ok {
		want := c.ChooseAbilityTarget(gs, seatIdx, source, candidates)
		for _, p := range candidates {
			if p != nil && p == want {
				return p
			}
		}
	}
	return def
}
