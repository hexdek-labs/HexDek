package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Smuggler's Share — "At the beginning of each end step, draw a card for
// each opponent who drew two or more cards this turn, then create a
// Treasure token for each opponent who had two or more lands enter the
// battlefield under their control this turn."
//
// The AST exported the whole effect as a parsed_effect_residual, so it
// did nothing at every end step (tape r9 g802: an opponent fetched two
// lands and drew four cards in turns where Share's controller got
// nothing). Draws are Turn.CardsDrawn; lands are Turn.LandsEntered
// (played or put onto the battlefield, so a fetched land counts).
func registerSmugglersShare(r *Registry) {
	r.OnTrigger("Smuggler's Share", "end_step", smugglersShareEndStep)
}

func smugglersShareEndStep(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "smugglers_share"
	if gs == nil || perm == nil || perm.Card == nil {
		return
	}
	seat := perm.Controller
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil || gs.Seats[seat].Lost {
		return
	}
	drewTwo, landsTwo := 0, 0
	for _, opp := range gs.Opponents(seat) {
		if opp < 0 || opp >= len(gs.Seats) {
			continue
		}
		s := gs.Seats[opp]
		if s == nil {
			continue
		}
		if s.Turn.CardsDrawn >= 2 {
			drewTwo++
		}
		if s.Turn.LandsEntered >= 2 {
			landsTwo++
		}
	}
	if drewTwo > 0 {
		gameengine.DrawN(gs, seat, drewTwo, perm)
	}
	for i := 0; i < landsTwo; i++ {
		gameengine.CreateTreasureToken(gs, seat)
	}
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat":      seat,
		"draws":     drewTwo,
		"treasures": landsTwo,
	})
}
