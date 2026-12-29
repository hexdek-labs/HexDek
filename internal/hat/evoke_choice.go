package hat

import (
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// evokeSacrificePays: with a permanent that copies sacrificed Elementals
// (Ashling, the Limitless), evoking one is worth it even when the full cost is
// affordable: it enters twice for no more mana. Copies of a legendary creature
// are left out, as they meet the legend rule with a later hard cast.
func evokeSacrificePays(gs *gameengine.GameState, seatIdx int, card *gameengine.Card, cost int) bool {
	if gs == nil || card == nil || cost > gameengine.ManaCostOf(card) || !cardHasType(card, "elemental") || cardHasType(card, "legendary") {
		return false
	}
	for _, p := range gs.Seats[seatIdx].Battlefield {
		if p == nil || p.Card == nil || p.Card.AST == nil || p.PhasedOut {
			continue
		}
		for _, ab := range p.Card.AST.Abilities {
			if t, ok := ab.(*gameast.Triggered); ok && t.Trigger.Event == "sac_nontoken_elemental" {
				return true
			}
		}
	}
	return false
}
