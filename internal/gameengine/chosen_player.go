package gameengine

import "github.com/hexdek/hexdek/internal/gameast"

// chosen_player.go — "As this creature enters, choose a player. This
// creature has protection from the chosen player." (True-Name Nemesis,
// #1220).
//
// choose_player picked a seat for a log line and kept nothing, and the
// static self_protection_from_chosen_player had no reader, so True-Name
// Nemesis could be blocked, burned and targeted by everyone. CR 702.16k:
// a permanent with protection from a player can't be targeted by spells
// or abilities that player controls, can't be blocked by creatures that
// player controls, and damage from sources that player controls is
// prevented. The choice is stored on the permanent; the three protection
// checks (CanBeTargetedBy, and attackerHasProtectionFromGS for blocking,
// combat damage and noncombat prevention) consult hasProtectionFromPlayer.
// The "owned but not controlled by another player" half of the rule is
// not modelled.

const chosenPlayerFlag = "chosen_player_plus1"

// setChosenPlayer records the chosen player on p (first choice wins: a
// new object after a zone change makes its own).
func setChosenPlayer(p *Permanent, seat int) {
	if p == nil || seat < 0 {
		return
	}
	if p.Flags == nil {
		p.Flags = map[string]int{}
	}
	if p.Flags[chosenPlayerFlag] == 0 {
		p.Flags[chosenPlayerFlag] = seat + 1
	}
}

// chosenPlayerOf returns the seat chosen for p, or -1.
func chosenPlayerOf(p *Permanent) int {
	if p == nil || p.Flags == nil || p.Flags[chosenPlayerFlag] <= 0 {
		return -1
	}
	return p.Flags[chosenPlayerFlag] - 1
}

// chooseThreateningOpponent picks the living opponent with the most total
// creature power (the player whose blockers and attackers matter most),
// ties to the first in turn order. -1 when there is none.
func chooseThreateningOpponent(gs *GameState, seat int) int {
	if gs == nil || seat < 0 || seat >= len(gs.Seats) {
		return -1
	}
	best, bestPow := -1, -1
	for _, opp := range gs.LivingOpponents(seat) {
		pow := 0
		for _, q := range gs.Seats[opp].Battlefield {
			if q != nil && q.IsCreature() {
				pow += q.Power()
			}
		}
		if pow > bestPow {
			best, bestPow = opp, pow
		}
	}
	return best
}

// hasProtectionFromPlayer reports whether p has "protection from the
// chosen player" and seat is that player.
func hasProtectionFromPlayer(p *Permanent, seat int) bool {
	if p == nil || p.Card == nil || p.Card.AST == nil || seat < 0 {
		return false
	}
	chosen := chosenPlayerOf(p)
	if chosen != seat {
		return false
	}
	for _, ab := range p.Card.AST.Abilities {
		if st, ok := ab.(*gameast.Static); ok && st.Modification != nil &&
			st.Modification.ModKind == "self_protection_from_chosen_player" {
			return true
		}
	}
	return false
}
