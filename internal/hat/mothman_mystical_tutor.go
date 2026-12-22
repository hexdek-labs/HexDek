package hat

import "github.com/hexdek/hexdek/internal/gameengine"

// ChooseMysticalTutor supplies a line-specific choice for the Mothman pilot.
// Returning nil leaves other decks on their existing tutor policy.
func (h *YggdrasilHat) ChooseMysticalTutor(gs *gameengine.GameState, seat int, legal []*gameengine.Card) (*gameengine.Card, string) {
	if !isMothmanPilot(gs, seat) {
		return nil, ""
	}
	ownPower := mothmanBoardPower(gs, seat)
	underPressure := false
	for _, opponent := range gs.Opponents(seat) {
		attack := mothmanBoardPower(gs, opponent)
		if attack >= gs.Seats[seat].Life || attack >= ownPower+6 {
			underPressure = true
			break
		}
	}
	if underPressure {
		if wipe := firstMothmanTutorChoice(legal, "Nuclear Fallout", "Toxic Deluge", "Damnation"); wipe != nil {
			return wipe, "board_pressure"
		}
	}
	if mill := firstMothmanTutorChoice(legal, "Maddening Cacophony", "Fractured Sanity",
		"Singularity Rupture", "Breach the Multiverse"); mill != nil {
		return mill, "mill_finish"
	}
	return nil, ""
}

func mothmanBoardPower(gs *gameengine.GameState, seat int) int {
	power := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && !p.PhasedOut && gs.IsCreatureOf(p) {
			power += max(0, gs.PowerOf(p))
		}
	}
	return power
}

func firstMothmanTutorChoice(legal []*gameengine.Card, names ...string) *gameengine.Card {
	for _, name := range names {
		for _, card := range legal {
			if card != nil && card.DisplayName() == name {
				return card
			}
		}
	}
	return nil
}
