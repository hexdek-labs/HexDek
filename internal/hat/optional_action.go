package hat

import "github.com/hexdek/hexdek/internal/gameengine"

// -- "You may <action>" (gameengine.OptionalActionChooser) ---------------

var (
	_ gameengine.OptionalActionChooser = (*YggdrasilHat)(nil)
	_ gameengine.OptionalActionChooser = (*GreedyHat)(nil)
	_ gameengine.OptionalActionChooser = (*PokerHat)(nil)
	_ gameengine.OptionalActionChooser = (*OctoHat)(nil)
	_ gameengine.OptionalActionChooser = (*MCTSHat)(nil)
)

// ChooseOptionalAction — baseline: the engine default.
func (*GreedyHat) ChooseOptionalAction(gs *gameengine.GameState, seatIdx int, offer gameengine.OptionalActionOffer) bool {
	return gameengine.DefaultOptionalActionDecision(gs, seatIdx, offer)
}

// ChooseOptionalAction — baseline: the engine default.
func (*OctoHat) ChooseOptionalAction(gs *gameengine.GameState, seatIdx int, offer gameengine.OptionalActionOffer) bool {
	return gameengine.DefaultOptionalActionDecision(gs, seatIdx, offer)
}

// ChooseOptionalAction defers to the wrapped Hat.
func (h *MCTSHat) ChooseOptionalAction(gs *gameengine.GameState, seatIdx int, offer gameengine.OptionalActionOffer) bool {
	if c, ok := h.Inner.(gameengine.OptionalActionChooser); ok && c != nil {
		return c.ChooseOptionalAction(gs, seatIdx, offer)
	}
	return gameengine.DefaultOptionalActionDecision(gs, seatIdx, offer)
}

// ChooseOptionalAction — the engine default.
func (h *YggdrasilHat) ChooseOptionalAction(gs *gameengine.GameState, seatIdx int, offer gameengine.OptionalActionOffer) bool {
	return gameengine.DefaultOptionalActionDecision(gs, seatIdx, offer)
}
