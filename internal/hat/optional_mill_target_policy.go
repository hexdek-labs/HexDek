package hat

import (
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// ChooseOptionalMillTarget spends optional mill on opponents. Returning an
// empty target declines the rest of the available choices.
func (h *YggdrasilHat) ChooseOptionalMillTarget(_ *gameengine.GameState, seat int, _ *gameast.Mill, legal []gameengine.Target) gameengine.Target {
	for _, target := range legal {
		if target.Kind == gameengine.TargetKindSeat && target.Seat != seat {
			return target
		}
	}
	return gameengine.Target{}
}
