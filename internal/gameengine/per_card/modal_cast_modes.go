package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// modal_cast_modes.go — per_card modal spells choose their modes as they
// are cast (CR 601.2b, 700.2a), not as they resolve.
//
// A per_card modal handler used to run its mode policy inside OnResolve,
// so it chose against the board as it was when the spell resolved: a
// Cryptic Command cast to counter a spell that had already left the stack
// drew a card instead, and a Pyroblast whose blue spell was gone destroyed
// a blue permanent. Now the policy runs from OnCast, while the spell is
// being cast, and records its pick with gameengine.SetCastModalModes; the
// OnResolve handler carries out exactly those modes (CastModalModes) and a
// counter mode whose spell is gone does nothing (CR 608.2b).

// modalCastPolicy picks the modes (0-based, printed order) for the modal
// spell on item as it is cast, and the spell a counter mode is aimed at.
type modalCastPolicy func(gs *gameengine.GameState, item *gameengine.StackItem) (modes []int, counter *gameengine.StackItem)

// onCastChooseModes wraps policy as an OnCast handler that records its
// pick as the spell's cast-time mode choice.
func onCastChooseModes(policy modalCastPolicy) CastHandler {
	return func(gs *gameengine.GameState, item *gameengine.StackItem) {
		if gs == nil || item == nil || item.Controller < 0 || item.Controller >= len(gs.Seats) {
			return
		}
		modes, counter := policy(gs, item)
		gameengine.SetCastModalModes(gs, item, modes, counter)
	}
}

// lockedCounterTarget returns the spell a counter mode chosen at cast is
// aimed at when it can still be countered, else nil (the mode does
// nothing, CR 608.2b), logging the fizzle.
func lockedCounterTarget(gs *gameengine.GameState, item *gameengine.StackItem, slug string) *gameengine.StackItem {
	t := gameengine.CastModalCounterTarget(item)
	if !gameengine.CastModalTargetLegal(gs, t) {
		emitFail(gs, slug, item.Card.DisplayName(), "counter_mode_target_gone", nil)
		return nil
	}
	return t
}
