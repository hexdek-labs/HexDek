package hat

import (
	"slices"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// ChooseSylvanLibraryCards protects early ramp and high-value payoffs from
// radiation and shuffles, while keeping useful cards on top when safe.
func (h *YggdrasilHat) ChooseSylvanLibraryCards(gs *gameengine.GameState, seat int, eligible []*gameengine.Card) []gameengine.SylvanLibraryChoice {
	if !isMothmanPilot(gs, seat) {
		return nil
	}
	player := gs.Seats[seat]
	rad := 0
	if gs.Active == seat && gs.Phase == "beginning" && gs.Step == "draw" {
		rad = player.Flags["rad_counters"]
	}
	pressure := 0
	for _, opponent := range gs.Opponents(seat) {
		pressure = max(pressure, mothmanBoardPower(gs, opponent))
	}
	canPayLife := player.Life-4-rad > max(12, pressure) && player.Flags["life_cant_change"] == 0

	mana := gameengine.AvailableResponseManaEstimate(gs, player)
	rank := func(card *gameengine.Card) int {
		if mothmanCanFundLibraryRamp(gs, seat, card) {
			return 4
		}
		switch card.DisplayName() {
		case "Bruvac the Grandiloquent":
			return 3
		case "Fathom Mage", "Danny Pink", "Psychic Corrosion", "Fractured Sanity", "Maddening Cacophony",
			"Nuclear Fallout", "Singularity Rupture", "Breach the Multiverse", "Bloodchief Ascension", "Mindcrank":
			if gameengine.CanPayCounterResponse(mana, card, gameengine.CalculateTotalCost(gs, card, seat), false) {
				return 2
			}
		}
		return 0
	}
	slices.SortStableFunc(eligible, func(a, b *gameengine.Card) int {
		return rank(b) - rank(a)
	})
	// Leave the best cards outside the two selections when possible.
	start := max(0, len(eligible)-2)
	selected := eligible[start:]
	willShuffle := false
	for _, card := range player.Hand {
		if card != nil && !slices.Contains(selected, card) && mothmanCanFundLibraryRamp(gs, seat, card) {
			willShuffle = true
			break
		}
	}

	choices := make([]gameengine.SylvanLibraryChoice, len(selected))
	for i, card := range selected {
		choices[i] = gameengine.SylvanLibraryChoice{Card: card, Reason: "save_life"}
	}
	if len(selected) == 2 && rank(selected[0]) >= 2 && canPayLife {
		pay := true
		switch {
		case willShuffle || mothmanCanFundLibraryRamp(gs, seat, selected[0]):
			choices[0].Reason = "protect_before_ramp_shuffle"
		case rad >= 2:
			choices[0].Reason = "protect_from_radiation"
		case rad == 0:
			choices[0].Reason, pay = "payable_engine_or_finish", rank(selected[0]) != 3 ||
				gameengine.CanPayCounterResponse(mana, selected[0], gameengine.CalculateTotalCost(gs, selected[0], seat), false)
		default:
			pay = false
		}
		choices[0].PayLife = pay
	}
	if rad > 0 && len(choices) == 2 {
		// Return the lower-value card first. With one rad counter and no
		// shuffle, the better card can still be drawn after the mill.
		choices[1].Reason = "return_first_for_radiation"
		choices[0], choices[1] = choices[1], choices[0]
	}
	return choices
}

func mothmanCanFundLibraryRamp(gs *gameengine.GameState, seat int, card *gameengine.Card) bool {
	if mothmanEarlyRamp(gs, seat, []*gameengine.Card{card}) == nil {
		return false
	}
	player := gs.Seats[seat]
	_, ok := gameengine.PlanOpeningLandPayment(gs, player, card, player.Battlefield, nil)
	return ok
}
