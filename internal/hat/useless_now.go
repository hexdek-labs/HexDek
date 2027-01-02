package hat

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// useless_now.go — spells that would do nothing if cast right now.
//
// MAS full games: x_zero (Walking Ballista cast with X = 0, dying at once:
// 26 of 30) and extra_combat (an extra combat spell with no creature to
// attack with, then no attack: 32 of 33 — Relentless Assault cast with no
// creatures at all). ChooseCastFromHand leaves them out of its pool.

// uselessNow reports whether casting c now does nothing.
func uselessNow(gs *gameengine.GameState, seatIdx int, c *gameengine.Card) bool {
	if c == nil || gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return false
	}
	return extraCombatWithoutAttackers(gs, seatIdx, c) || extraCombatBeforeFirstAttack(gs, seatIdx, c) ||
		zeroXCreature(gs, seatIdx, c) || selfLethalNow(gs, seatIdx, c) || drawsPastTheLibrary(gs, seatIdx, c)
}

// extraCombatBeforeFirstAttack: an extra combat that comes "after this main
// phase" (Relentless Assault, Seize the Day), in the first main phase
// before anything has attacked: cast it in the second main phase, after
// the first combat, so the creatures attack twice (MAS full games,
// extra_combat "before any attack": Relentless Assault cast precombat).
func extraCombatBeforeFirstAttack(gs *gameengine.GameState, seatIdx int, c *gameengine.Card) bool {
	if gs.Step != "precombat_main" || !strings.Contains(gameengine.OracleTextLower(c), "after this main phase") ||
		!strings.Contains(gameengine.OracleTextLower(c), "additional combat phase") {
		return false
	}
	for _, p := range gs.Seats[seatIdx].Battlefield {
		if p != nil && p.Flags != nil && p.Flags["_attacked_turn"] == gs.Turn {
			return false
		}
	}
	return true
}

// extraCombatWithoutAttackers: an instant or sorcery that gives an
// additional combat phase while no creature could attack in it.
func extraCombatWithoutAttackers(gs *gameengine.GameState, seatIdx int, c *gameengine.Card) bool {
	if !(cardHasType(c, "instant") || cardHasType(c, "sorcery")) ||
		!strings.Contains(gameengine.OracleTextLower(c), "additional combat phase") {
		return false
	}
	for _, p := range gs.Seats[seatIdx].Battlefield {
		if p == nil || !p.IsCreature() || gs.PowerOf(p) <= 0 || gs.HasKeywordOf(p, "defender") {
			continue
		}
		if p.SummoningSick && !gs.HasKeywordOf(p, "haste") {
			continue
		}
		// Untapped, or it attacked this turn (these spells untap the
		// creatures that attacked).
		if !p.Tapped || (p.Flags != nil && p.Flags["_attacked_turn"] == gs.Turn) {
			return false
		}
	}
	return true
}

// zeroXCreature: a creature with {X} in its cost and base toughness 0 (it
// enters with X counters: Walking Ballista, Hangarback Walker) when the
// spare mana makes X at most 0, so it dies as it enters.
func zeroXCreature(gs *gameengine.GameState, seatIdx int, c *gameengine.Card) bool {
	if !cardHasType(c, "creature") || c.BaseToughness != 0 || !gameengine.ManaCostContainsX(c) {
		return false
	}
	xs := strings.Count(strings.ToUpper(c.ManaCostString), "{X}")
	if xs < 1 {
		xs = 1
	}
	spare := gameengine.AvailableManaEstimate(gs, gs.Seats[seatIdx]) - gameengine.CalculateTotalCost(gs, c, seatIdx)
	return spare/xs < 1
}
