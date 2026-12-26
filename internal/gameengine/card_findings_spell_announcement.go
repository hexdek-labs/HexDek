package gameengine

import "github.com/hexdek/hexdek/internal/gameast"

// prepareSupportedSpellAnnouncement fixes the cast-time choices of the
// two supported spell shapes before mana or additional costs are paid.
// CR 601.2b-c. A nonmatching effect and its targets are unchanged.
func prepareSupportedSpellAnnouncement(gs *GameState, seat int, eff gameast.Effect, targets []Target) (gameast.Effect, []Target, error) {
	eff = announceNonSubtypeModal(gs, seat, eff)
	if graveyardReturnRoll(eff) {
		chosen, err := planGraveyardReturnRollTargets(gs, seat, targets)
		return eff, chosen, err
	}
	return eff, targets, nil
}
