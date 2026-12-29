package tournament

import "github.com/hexdek/hexdek/internal/gameengine"

// onlyEvokeAffordable reports a hand card seatIdx can cast for its evoke cost
// but not for its full cost. CastSpell then asks the Hat about evoking; a card
// that is affordable either way takes the ordinary path to the same question.
func onlyEvokeAffordable(gs *gameengine.GameState, seatIdx int, c *gameengine.Card, mana int) bool {
	if !gameengine.CanPayEvoke(gs, seatIdx, c) {
		return false
	}
	if gameengine.CalculateTotalCost(gs, c, seatIdx) <= mana && gameengine.CanSupplyColoredPips(gs.Seats[seatIdx].Mana, c) {
		return false
	}
	if blocked, _ := gameengine.SpellCapBlocksCast(gs, seatIdx, c); blocked {
		return false
	}
	return !needsTargetCreature(c) || hasTargetCreature(gs, seatIdx)
}
