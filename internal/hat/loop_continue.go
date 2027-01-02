package hat

import "github.com/hexdek/hexdek/internal/gameengine"

// loop_continue.go — keep running an activation loop that is working.
//
// ChooseActivation scores with UCB1, so each time the same activation is
// chosen its score falls, and a combo loop that needs many activations
// (Walking Ballista pinging with Heliod's lifelink; Kiki-Jiki copying
// Zealous Conscripts; a sacrifice outlet with Zulaport Cutthroat) stopped
// after one or two (MAS decision boards, combo wins). When the last
// activation this hat chose made progress (an opponent lost life or left
// the game, or our board grew) and it is offered again this turn, choose it
// again.

type loopStep struct {
	perm    *gameengine.Permanent
	ability int
	turn    int
	before  gameengine.ActivationProgress
	set     bool
}

// continueLoop returns the last chosen activation when it made progress
// and is offered again this turn, and records the choice it returns.
// It returns nil (and forgets the last step) otherwise.
func (h *YggdrasilHat) continueLoop(gs *gameengine.GameState, seatIdx int, options []gameengine.Activation) *gameengine.Activation {
	now := gameengine.ActivationProgressOf(gs, seatIdx)
	last := h.lastAct
	h.lastAct = loopStep{}
	if !last.set || last.turn != gs.Turn || !now.Beats(last.before) {
		return nil
	}
	for i := range options {
		if options[i].Permanent == last.perm && options[i].Ability == last.ability {
			h.lastAct = loopStep{perm: last.perm, ability: last.ability, turn: gs.Turn, before: now, set: true}
			return &options[i]
		}
	}
	return nil
}

// noteActivation records the activation ChooseActivation is returning, so
// the next call can tell whether it made progress.
func (h *YggdrasilHat) noteActivation(gs *gameengine.GameState, seatIdx int, opt *gameengine.Activation) *gameengine.Activation {
	if opt != nil {
		h.lastAct = loopStep{perm: opt.Permanent, ability: opt.Ability, turn: gs.Turn, before: gameengine.ActivationProgressOf(gs, seatIdx), set: true}
	}
	return opt
}
