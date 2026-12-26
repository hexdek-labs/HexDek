package gameengine

import "github.com/hexdek/hexdek/internal/gameast"

// choice_mode_legality.go — a mode whose required target has no legal
// choice can't be chosen, and a modal spell with no choosable mode can't
// be cast (CR 700.2a, 601.2c). Tape r14 g1302 #290: Soul Transfer was cast
// choosing "Return target creature or planeswalker card from your
// graveyard to your hand" with only Cloudshift in the graveyard
// (target_count=0) and resolved doing nothing.

// legalChoiceOptions returns the indices of e's options that have legal
// targets for seatIdx.
func legalChoiceOptions(gs *GameState, seatIdx int, card *Card, e *gameast.Choice) []int {
	if e == nil {
		return nil
	}
	var out []int
	for i, opt := range e.Options {
		if counterBodyNeedsSpell(opt) && !stackHasCounterableSpell(gs) {
			continue
		}
		if effectTargetsExist(gs, seatIdx, card, opt) {
			out = append(out, i)
		}
	}
	return out
}
