package per_card

import "github.com/hexdek/hexdek/internal/gameengine"

// The printed life-payment replacement for these cards is also available
// when a deck or test fixture provides a name without its Oracle text.
func init() {
	gameengine.EntryLifePaymentHook = func(card *gameengine.Card) int {
		switch card.DisplayName() {
		case "Watery Grave", "Steam Vents", "Breeding Pool", "Blood Crypt", "Overgrown Tomb",
			"Sacred Foundry", "Stomping Ground", "Godless Shrine", "Hallowed Fountain", "Temple Garden":
			return 2
		}
		return 0
	}
}
