package gameengine

import (
	"sort"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// attack_requirement_player.go — "Each opponent must attack you or a
// planeswalker you control with at least one creature each combat if
// able" (Trove of Temptation). The clause exports as a parsed_tail static
// nothing read, so opponents attacked whoever they liked (tape r6 g502
// #482, #535, #711, #912).
//
// CR 508.1d: the attacking player must obey as many requirements as
// possible without breaking a restriction, and is never required to pay a
// cost to attack. So for each opponent controlling such a permanent, if
// any creature the active player could declare is able to attack that
// player, one attacker is sent at them: an attacker the Hat already chose
// if one can, otherwise one more legal creature. A Propaganda-style tax
// that can't be paid still stops it later in the declaration (no cost has
// to be paid).

const playerAttackRequirementText = "must attack you or a planeswalker you control with at least one creature each combat if able"

// permHasPlayerAttackRequirement reports whether p carries the Trove
// clause.
func permHasPlayerAttackRequirement(p *Permanent) bool {
	if p == nil || p.Card == nil || p.Card.AST == nil || p.PhasedOut {
		return false
	}
	for _, ab := range p.Card.AST.Abilities {
		if st, ok := ab.(*gameast.Static); ok && strings.Contains(strings.ToLower(st.Raw), playerAttackRequirementText) {
			return true
		}
	}
	return false
}

// playerAttackRequirementSeats: the living opponents of attackerSeat that
// demand to be attacked this combat, in seat order.
func playerAttackRequirementSeats(gs *GameState, livingOpps []int) []int {
	var out []int
	for _, opp := range livingOpps {
		if opp < 0 || opp >= len(gs.Seats) || gs.Seats[opp] == nil {
			continue
		}
		for _, p := range gs.Seats[opp].Battlefield {
			if p != nil && p.Controller == opp && permHasPlayerAttackRequirement(p) {
				out = append(out, opp)
				break
			}
		}
	}
	sort.Ints(out)
	return out
}

// enforcePlayerAttackRequirements returns the attacker list (possibly with
// one more legal creature added per demanding player) and the defender
// each forced attacker must be assigned.
func enforcePlayerAttackRequirements(gs *GameState, chosen, legal []*Permanent, livingOpps []int) ([]*Permanent, map[*Permanent]int) {
	if gs == nil || len(legal) == 0 {
		return chosen, nil
	}
	demanding := playerAttackRequirementSeats(gs, livingOpps)
	if len(demanding) == 0 {
		return chosen, nil
	}
	forced := map[*Permanent]int{}
	canAttack := func(p *Permanent, seat int) bool {
		for _, s := range filterGoaderFromDefenders(gs, p, filterAttackUnlessDefenders(gs, p, livingOpps)) {
			if s == seat {
				return true
			}
		}
		return false
	}
	inChosen := map[*Permanent]bool{}
	for _, p := range chosen {
		inChosen[p] = true
	}
	for _, seat := range demanding {
		var pick *Permanent
		for _, p := range chosen {
			if _, taken := forced[p]; !taken && canAttack(p, seat) {
				pick = p
				break
			}
		}
		if pick == nil {
			for _, p := range legal {
				if _, taken := forced[p]; !taken && !inChosen[p] && canAttack(p, seat) {
					pick = p
					chosen = append(chosen, p)
					inChosen[p] = true
					break
				}
			}
		}
		if pick == nil {
			continue // no creature is able to attack that player
		}
		forced[pick] = seat
		gs.LogEvent(Event{
			Kind:   "attack_requirement",
			Seat:   pick.Controller,
			Source: pick.Card.DisplayName(),
			Details: map[string]interface{}{
				"defender": seat,
				"reason":   "must_attack_player",
				"rule":     "508.1d",
			},
		})
	}
	return chosen, forced
}
