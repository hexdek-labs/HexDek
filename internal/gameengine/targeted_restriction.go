package gameengine

import (
	"regexp"
	"strconv"
	"strings"
)

// targeted_restriction.go — #1468: "target creature can't block this
// turn", "target creature can't be blocked this turn", "target creature
// an opponent controls can't attack or block until your next turn",
// "this creature can't be blocked this turn".
//
// The restriction arm of resolveModificationEffect stamped
// Flags["cant_block"] / ["cant_attack"] / ["unblockable"] on the SOURCE
// permanent and never cleared them, whatever the sentence said:
// Labyrinth Adversary's "target creature can't block this turn" left
// Labyrinth Adversary itself unable to block for the rest of the game
// (Flags["cant_block"] is read by canBlockProfiled) and the targeted
// creature free to block. The residual "can't block" matcher picked the
// right kind of creature but also wrote the permanent flag. ~110 corpus
// nodes have this shape (30 triggered + 21 activated "can't block this
// turn", 21 + 10 + 8 "can't be blocked this turn", ...).
//
// resolveTargetedRestriction reads the subject, the restriction and the
// duration, and applies it to the right permanent for the right time:
//
//	can't be blocked -> Flags[unblockable_eot]
//	can't block      -> Flags[cant_block_eot] / [cant_block_utnt]
//	can't attack     -> Flags[cant_attack_eot] / [cant_attack_utnt]
//
// *_eot is cleared in the §514.2 cleanup step; *_utnt holds the seat
// (plus one) whose next turn ends it and is cleared in that seat's untap
// step. A sentence without a duration, or with a rider this file can't
// read, returns false and keeps the caller's historical behaviour.

var reTargetedRestriction = regexp.MustCompile(`^(target creature(?: an opponent controls| you control| defending player controls)?(?: with power (\d+) or less)?|~|this creature) can'?t (attack or block|attack|block|be blocked) (this turn|this combat|until your next turn)$`)

const (
	flagCantBlockEOT   = "cant_block_eot"
	flagCantAttackEOT  = "cant_attack_eot"
	flagCantBlockUTNT  = "cant_block_utnt"
	flagCantAttackUTNT = "cant_attack_utnt"
	flagUnblockableEOT = "unblockable_eot"
	// flagUnblockableBySeatEOT holds seat+1 of the player whose creatures
	// can't block this creature this turn (The Black Gate).
	flagUnblockableBySeatEOT = "unblockable_by_seat_eot"
)

// SetUnblockableBySeatEOT makes p unblockable by creatures seat controls
// until end of turn ("target creature can't be blocked by creatures that
// player controls this turn": The Black Gate). Cleared at cleanup.
func SetUnblockableBySeatEOT(p *Permanent, seat int) {
	if p == nil || seat < 0 {
		return
	}
	if p.Flags == nil {
		p.Flags = map[string]int{}
	}
	p.Flags[flagUnblockableBySeatEOT] = seat + 1
}

// unblockableBySeat reports whether attacker can't be blocked by creatures
// seat controls this turn.
func unblockableBySeat(attacker *Permanent, seat int) bool {
	return attacker != nil && attacker.Flags != nil && seat >= 0 &&
		attacker.Flags[flagUnblockableBySeatEOT] == seat+1
}

func resolveTargetedRestriction(gs *GameState, src *Permanent, text string) bool {
	if gs == nil {
		return false
	}
	t := strings.ToLower(strings.TrimSpace(text))
	t = strings.TrimSuffix(t, ".")
	m := reTargetedRestriction.FindStringSubmatch(t)
	if m == nil {
		return false
	}
	subject, verb, dur := m[1], m[3], m[4]
	maxPower := -1
	if m[2] != "" {
		maxPower, _ = strconv.Atoi(m[2])
	}
	if verb == "be blocked" && dur == "until your next turn" {
		return false
	}
	seat := controllerSeat(src)

	var target *Permanent
	switch {
	case subject == "~" || subject == "this creature":
		if src == nil || !IsEffectivelyOnBattlefield(gs, src) {
			return false
		}
		target = src
	default:
		ownSide := verb == "be blocked"
		switch {
		case strings.Contains(subject, "you control"):
			ownSide = true
		case strings.Contains(subject, "an opponent controls"), strings.Contains(subject, "defending player controls"):
			ownSide = false
		}
		target = pickRestrictionTarget(gs, seat, ownSide, verb, maxPower)
		if target == nil {
			return false
		}
	}

	if target.Flags == nil {
		target.Flags = map[string]int{}
	}
	switch verb {
	case "be blocked":
		target.Flags[flagUnblockableEOT] = 1
	case "block":
		setRestrictionFlag(target, flagCantBlockEOT, flagCantBlockUTNT, dur, seat)
	case "attack":
		setRestrictionFlag(target, flagCantAttackEOT, flagCantAttackUTNT, dur, seat)
	case "attack or block":
		setRestrictionFlag(target, flagCantBlockEOT, flagCantBlockUTNT, dur, seat)
		setRestrictionFlag(target, flagCantAttackEOT, flagCantAttackUTNT, dur, seat)
	}
	gs.LogEvent(Event{
		Kind:   "restriction_applied",
		Seat:   seat,
		Source: sourceName(src),
		Details: map[string]interface{}{
			"target_card": target.Card.DisplayName(),
			"restriction": "can't " + verb,
			"duration":    dur,
		},
	})
	return true
}

func setRestrictionFlag(p *Permanent, eotKey, utntKey, dur string, seat int) {
	if dur == "until your next turn" {
		p.Flags[utntKey] = seat + 1
		return
	}
	p.Flags[eotKey] = 1
}

// pickRestrictionTarget chooses the creature a restriction lands on: an
// opponent's biggest creature for "can't block / can't attack", the
// controller's biggest creature that isn't already unblockable for
// "can't be blocked".
func pickRestrictionTarget(gs *GameState, seat int, ownSide bool, verb string, maxPower int) *Permanent {
	var best *Permanent
	bestPow := -1 << 30
	consider := func(p *Permanent) {
		if p == nil || p.Card == nil || !p.IsCreature() || p.PhasedOut {
			return
		}
		if !CanBeTargetedBy(gs, p, seat) {
			return
		}
		pow := gs.PowerOf(p)
		if maxPower >= 0 && pow > maxPower {
			return
		}
		if verb == "be blocked" && (keywordActive(gs, p, "unblockable") || restrictedFromBeingBlocked(p)) {
			return
		}
		if pow > bestPow {
			best, bestPow = p, pow
		}
	}
	if ownSide {
		if seat >= 0 && seat < len(gs.Seats) && gs.Seats[seat] != nil {
			for _, p := range gs.Seats[seat].Battlefield {
				consider(p)
			}
		}
		return best
	}
	for _, opp := range gs.LivingOpponents(seat) {
		if gs.Seats[opp] == nil {
			continue
		}
		for _, p := range gs.Seats[opp].Battlefield {
			consider(p)
		}
	}
	return best
}

// restrictedFromBlocking / restrictedFromAttacking read the timed
// restriction flags.
func restrictedFromBlocking(p *Permanent) bool {
	return p != nil && p.Flags != nil && (p.Flags[flagCantBlockEOT] > 0 || p.Flags[flagCantBlockUTNT] > 0)
}

func restrictedFromBeingBlocked(p *Permanent) bool {
	return p != nil && p.Flags != nil && p.Flags[flagUnblockableEOT] > 0
}

func restrictedFromAttacking(p *Permanent) bool {
	return p != nil && p.Flags != nil && (p.Flags[flagCantAttackEOT] > 0 || p.Flags[flagCantAttackUTNT] > 0)
}

// clearUntilNextTurnRestrictions ends the "until your next turn"
// restrictions seat imposed, at the start of seat's turn.
func clearUntilNextTurnRestrictions(gs *GameState, seat int) {
	if gs.Flags != nil {
		delete(gs.Flags, attackTaxUTNTKey(seat))
		delete(gs.Flags, opponentAttackRequirementKey(seat))
	}
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range s.Battlefield {
			if p == nil || p.Flags == nil {
				continue
			}
			if p.Flags[flagCantBlockUTNT] == seat+1 {
				delete(p.Flags, flagCantBlockUTNT)
			}
			if p.Flags[flagCantAttackUTNT] == seat+1 {
				delete(p.Flags, flagCantAttackUTNT)
			}
		}
	}
}
