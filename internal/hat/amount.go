package hat

import "github.com/hexdek/hexdek/internal/gameengine"

// amount.go — every player implementation's answer to the engine's "how
// many / how much" decision (gameengine.AmountChooser): "pay any amount
// of life", "sacrifice any number of creatures", "discard any number of
// cards". See internal/gameengine/amount_choice.go.

var (
	_ gameengine.AmountChooser = (*GreedyHat)(nil)
	_ gameengine.AmountChooser = (*OctoHat)(nil)
	_ gameengine.AmountChooser = (*MCTSHat)(nil)
	_ gameengine.AmountChooser = (*YggdrasilHat)(nil)
)

// ChooseAmount — the shared simple policy.
func (*GreedyHat) ChooseAmount(gs *gameengine.GameState, seatIdx int, req gameengine.AmountRequest) int {
	return gameengine.DefaultAmount(gs, seatIdx, req)
}

// ChooseAmount — the maximum, to stress the "that many" follow-ups.
func (*OctoHat) ChooseAmount(gs *gameengine.GameState, seatIdx int, req gameengine.AmountRequest) int {
	return req.Max
}

// ChooseAmount delegates to the inner hat.
func (h *MCTSHat) ChooseAmount(gs *gameengine.GameState, seatIdx int, req gameengine.AmountRequest) int {
	if ac, ok := h.Inner.(gameengine.AmountChooser); ok {
		return ac.ChooseAmount(gs, seatIdx, req)
	}
	return gameengine.DefaultAmount(gs, seatIdx, req)
}

// ChooseAmount starts from the shared policy. Life paid never leaves the
// seat within reach of the opponents' combined board power next turn.
func (h *YggdrasilHat) ChooseAmount(gs *gameengine.GameState, seatIdx int, req gameengine.AmountRequest) int {
	n := gameengine.DefaultAmount(gs, seatIdx, req)
	if req.Kind == "pay_life" && gs != nil && seatIdx >= 0 && seatIdx < len(gs.Seats) && gs.Seats[seatIdx] != nil {
		threat := 0
		for _, opp := range gs.Opponents(seatIdx) {
			for _, p := range gs.Seats[opp].Battlefield {
				if p != nil && gs.IsCreatureOf(p) {
					threat += gs.PowerOf(p)
				}
			}
		}
		if max := gs.Seats[seatIdx].Life - threat - 1; n > max {
			n = max
		}
		if n < req.Min {
			n = req.Min
		}
	}
	h.emitDecisionEvent(gs, seatIdx, "amount", map[string]interface{}{
		"kind": req.Kind, "chosen": n, "min": req.Min, "max": req.Max, "per": req.Per,
	})
	return n
}
