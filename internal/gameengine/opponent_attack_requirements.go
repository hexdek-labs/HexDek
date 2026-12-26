package gameengine

import "strconv"

// Opponent attack requirements are continuous rules effects created by a
// resolving ability. They are not goad counters/flags on the creatures:
// newly created creatures and creatures changing control are affected too.
// CR 508.1d, 611.2c. The source permanent need not remain in play.
func opponentAttackRequirementKey(seat int) string {
	return "opponent_attack_requirement_utnt_" + strconv.Itoa(seat)
}

func RegisterOpponentAttackRequirementUntilNextTurn(gs *GameState, seat int) {
	if gs == nil || seat < 0 || seat >= len(gs.Seats) || SeatHasLeftGame(gs, seat) {
		return
	}
	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	gs.Flags[opponentAttackRequirementKey(seat)]++
}

func opponentAttackRequirements(gs *GameState, attacker int) map[int]int {
	if gs == nil {
		return nil
	}
	var out map[int]int
	for seat := range gs.Seats {
		if seat == attacker {
			continue
		}
		if n := gs.Flags[opponentAttackRequirementKey(seat)]; n > 0 {
			if out == nil {
				out = map[int]int{}
			}
			out[seat] = n
		}
	}
	return out
}

// A player is never required to pay a cost to attack (CR 508.1d).
func freeRequirementDefenders(gs *GameState, p *Permanent, defenders []int) []int {
	var free []int
	for _, seat := range defenders {
		if propagandaTaxFor(gs, seat) == 0 {
			free = append(free, seat)
		}
	}
	return free
}

// Select defenders satisfying the greatest number of the creature's
// attack-away requirements, including genuine goad. Do not require a
// payment merely to satisfy another requirement. This is the per-creature
// stage, not a global solver for competing requirements across attackers.
func opponentRequirementDefenders(gs *GameState, p *Permanent, defenders []int, requirements map[int]int) []int {
	if free := freeRequirementDefenders(gs, p, defenders); len(free) > 0 {
		defenders = free
	}
	if IsGoaded(p, gs.Turn) {
		goaders := activeGoaders(p, gs.Turn)
		if len(goaders) == 0 {
			if seat, ok := GoadedBySeat(p, gs.Turn); ok {
				goaders = []int{seat}
			}
		}
		for _, seat := range goaders {
			requirements[seat]++
		}
	}
	var best []int
	penalty := int(^uint(0) >> 1)
	for _, seat := range defenders {
		n := requirements[seat]
		if n < penalty {
			penalty = n
			best = best[:0]
		}
		if n == penalty {
			best = append(best, seat)
		}
	}
	return best
}

// CR 800.4m: expire only at the position where a departed player would
// have begun a turn. Other players' extra turns do not consume this duration.
func expireDepartedOpponentRequirementsBetween(gs *GameState, from, next int) {
	if gs == nil {
		return
	}
	for step := 1; step < len(gs.Seats); step++ {
		seat := (from + step) % len(gs.Seats)
		if seat == next {
			break
		}
		if !seatIsLive(gs, seat) {
			delete(gs.Flags, opponentAttackRequirementKey(seat))
		}
	}
}
