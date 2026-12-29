package hat

import (
	"slices"
	"strings"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// saveBoardResponse answers an opponent's mass removal with a card that
// shields the whole board.
func saveBoardResponse(gs *gameengine.GameState, seat int, top *gameengine.StackItem) *gameengine.StackItem {
	if top.Card == nil || top.Controller == seat {
		return nil
	}
	text := gameengine.OracleTextLower(top.Card)
	destroys := strings.Contains(text, "destroy all") || strings.Contains(text, "destroy each") || strings.Contains(text, "damage to each creature")
	if !destroys && !strings.Contains(text, "exile all") && !strings.Contains(text, "all creatures get -") && !strings.Contains(text, "each creature gets -") {
		return nil
	}
	if !slices.ContainsFunc(gs.Seats[seat].Battlefield, func(p *gameengine.Permanent) bool { return p != nil && p.IsCreature() && !p.PhasedOut }) {
		return nil
	}
	mana := gameengine.AvailableResponseManaEstimate(gs, gs.Seats[seat])
	for _, c := range gs.Seats[seat].Hand {
		if c == nil {
			continue
		}
		t := gameengine.OracleTextLower(c)
		// The exporter replaces Clever Concealment's sentence with a marker.
		shields := strings.Contains(t, "permanents you control phase out") || strings.Contains(t, "phase_out_nonland_yours") || destroys && !strings.Contains(t, "choose one") &&
			(strings.Contains(t, "permanents you control gain indestructible") || strings.Contains(t, "creatures you control gain indestructible"))
		if shields && cardHasType(c, "instant") && gameengine.CanPayColoredCost(mana, c) {
			return &gameengine.StackItem{Card: c, Controller: seat}
		}
	}
	return nil
}
