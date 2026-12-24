package gameengine

import "strings"

// RepeatMillTwoOnSharedNonlandColor describes a mill-two instruction
// repeated for the same target whenever two nonland cards share a color.
const RepeatMillTwoOnSharedNonlandColor = "repeat_mill_two_on_shared_nonland_color"

func resolveRepeatMillTwo(gs *GameState, src *Permanent, seats []int) {
	if len(seats) != 1 {
		return
	}
	for {
		results := MillBatch(gs, seats, 2, src)
		logMillResults(gs, src, results)
		if len(results) != 1 || !milledNonlandsShareColor(results[0].Cards) {
			return
		}
	}
}

func milledNonlandsShareColor(cards []*Card) bool {
	seen := make(map[string]bool)
	for _, card := range cards {
		if card == nil || CardHasTypeExact(card, "land") {
			continue
		}
		for _, color := range card.Colors {
			color = strings.ToUpper(color)
			if len(color) == 1 && strings.Contains("WUBRG", color) && seen[color] {
				return true
			}
		}
		for _, color := range card.Colors {
			seen[strings.ToUpper(color)] = true
		}
	}
	return false
}
