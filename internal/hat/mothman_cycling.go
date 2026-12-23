package hat

import "github.com/hexdek/hexdek/internal/gameengine"

// ChooseEndStepCycling trades an excess tapped land for a fresh draw.
func (h *YggdrasilHat) ChooseEndStepCycling(gs *gameengine.GameState, seat int) *gameengine.Card {
	if !isMothmanPilot(gs, seat) {
		return nil
	}
	lands := 0
	player := gs.Seats[seat]
	for _, land := range player.Battlefield {
		if land != nil && !land.PhasedOut && land.IsLand() {
			lands++
		}
	}
	if lands < 3 || len(player.Library) == 0 {
		return nil
	}
	for _, card := range player.Hand {
		if card != nil && card.DisplayName() == "Lonely Sandbar" {
			return card
		}
	}
	return nil
}
