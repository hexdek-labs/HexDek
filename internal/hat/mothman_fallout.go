package hat

import "github.com/hexdek/hexdek/internal/gameengine"

func mothmanFalloutX(gs *gameengine.GameState, seat, available int) int {
	if available <= 0 {
		return 0
	}
	maxThreat := 0
	for _, opponent := range gs.Opponents(seat) {
		for _, creature := range gs.Seats[opponent].Battlefield {
			if creature == nil || creature.PhasedOut || !gs.IsCreatureOf(creature) || gs.PowerOf(creature) <= 0 {
				continue
			}
			x := (gs.ToughnessOf(creature) + 1) / 2
			if x <= available {
				maxThreat = max(maxThreat, x)
			}
		}
	}
	return maxThreat
}
