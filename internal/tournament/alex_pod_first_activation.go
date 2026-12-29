package tournament

import "github.com/hexdek/hexdek/internal/gameengine"

// runFirstActivation uses the ability a deck plan wants before the main phase
// spends the mana on spells.
func runFirstActivation(gs *gameengine.GameState, seatIdx int) bool {
	h, ok := gs.Seats[seatIdx].Hat.(interface {
		FirstActivation(*gameengine.GameState, int) *gameengine.Activation
	})
	if !ok {
		return false
	}
	a := h.FirstActivation(gs, seatIdx)
	return a != nil && gameengine.ActivateNow(gs, seatIdx, a.Permanent, a.Ability, gameengine.AbilityManaValue(a.Permanent, a.Ability))
}
