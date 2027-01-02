package hat

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// protect_response.go — save our creatures from removal on the stack.
//
// MAS decision boards shield-the-board (Heroic Intervention against a
// sweeper), new-blink-to-save (Ephemerate against Murder on Sun Titan):
// with no counterspell the hat only looked for removal of its own, and
// let the opponent's spell resolve. It now answers a sweeper with a mass
// protector, and removal aimed at a key creature with a mass or
// single-target protector or a blink on that creature.

// maybeCastProtection returns the protective instant to cast in response to
// top, or nil.
func (h *YggdrasilHat) maybeCastProtection(gs *gameengine.GameState, seatIdx int, top *gameengine.StackItem) *gameengine.StackItem {
	if top == nil || top.Controller == seatIdx || top.Card == nil {
		return nil
	}
	sweeper := isSweeperText(gameengine.OracleTextLower(top.Card)) && ourCreatureCount(gs, seatIdx) >= 1
	var victim *gameengine.Permanent
	if !sweeper {
		if !h.removalOnOurKeyCreature(gs, seatIdx, top) {
			return nil
		}
		for _, t := range top.Targets {
			if t.Permanent != nil && t.Permanent.Controller == seatIdx {
				victim = t.Permanent
				break
			}
		}
		if victim == nil {
			return nil
		}
	}
	seat := gs.Seats[seatIdx]
	colored := gameengine.AvailableColoredManaEstimate(gs, seat)
	for _, c := range seat.Hand {
		if c == nil || !typeLineContains(c, "instant") || !gameengine.CanPayColoredCost(colored, c) {
			continue
		}
		ot := gameengine.OracleTextLower(c)
		if isMassProtector(ot) {
			return &gameengine.StackItem{Card: c, Controller: seatIdx, Effect: gameengine.CollectSpellEffectOf(c)}
		}
		if victim != nil && isSingleProtector(ot) {
			return &gameengine.StackItem{Card: c, Controller: seatIdx, Effect: gameengine.CollectSpellEffectOf(c),
				Targets: []gameengine.Target{{Kind: gameengine.TargetKindPermanent, Permanent: victim, Seat: seatIdx}}}
		}
	}
	return nil
}

func isSweeperText(ot string) bool {
	return strings.Contains(ot, "destroy all") || strings.Contains(ot, "exile all") ||
		(strings.Contains(ot, "damage to each creature"))
}

// isMassProtector: "permanents / creatures you control gain indestructible
// / hexproof" (Heroic Intervention, Flawless Maneuver).
func isMassProtector(ot string) bool {
	return (strings.Contains(ot, "permanents you control gain") || strings.Contains(ot, "creatures you control gain")) &&
		(strings.Contains(ot, "indestructible") || strings.Contains(ot, "hexproof"))
}

// isSingleProtector: a target creature of ours gains indestructible /
// hexproof / protection, or is blinked (Ephemerate, Cloudshift).
func isSingleProtector(ot string) bool {
	if strings.Contains(ot, "target creature you control gains") &&
		(strings.Contains(ot, "indestructible") || strings.Contains(ot, "hexproof") || strings.Contains(ot, "protection")) {
		return true
	}
	return strings.Contains(ot, "exile target creature you control, then return") ||
		strings.Contains(ot, "exile target creature you control. return")
}
