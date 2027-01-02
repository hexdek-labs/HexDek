package hat

import (
	"sort"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// crack_back.go — keep enough blockers home to survive the counterattack.
//
// MAS full games (left_open): a player attacked with creatures it needed
// on defense and died before its next turn to damage those creatures could
// have blocked. ChooseAttackers had no look at the counterattack; the only
// hold-back was the overcommitment guard, which keeps one value creature
// home when three or more attack.

// counterattackDamage estimates the damage one opponent can deal to seat
// before its next turn if home is what stays back to block: the worst
// opponent attacks with every creature it controls (they untap first), and
// each home creature blocks that opponent's biggest attacker it can legally
// block. It is the worst single opponent, not the sum of all of them: in a
// four-player game the sum nearly always exceeded our life late in the
// game, so the guard decided it was dead either way and kept nothing home
// (MAS full games, left_open: Thrasios attacked, then Void Winnower's 11
// killed its controller at 11 life).
func counterattackDamage(gs *gameengine.GameState, seatIdx int, home []*gameengine.Permanent) int {
	worst := 0
	for i, s := range gs.Seats {
		if i == seatIdx || s == nil || s.Lost || s.LeftGame {
			continue
		}
		var atks []*gameengine.Permanent
		for _, p := range s.Battlefield {
			if p != nil && p.IsCreature() && gs.PowerOf(p) > 0 && !gs.HasKeywordOf(p, "defender") {
				atks = append(atks, p)
			}
		}
		sort.SliceStable(atks, func(a, b int) bool { return gs.PowerOf(atks[a]) > gs.PowerOf(atks[b]) })
		blocked := make([]bool, len(atks))
		for _, b := range home {
			for j, a := range atks {
				if blocked[j] {
					continue
				}
				if gameengine.CanBlockGS(gs, a, b) {
					blocked[j] = true
					break
				}
			}
		}
		total := 0
		for j, a := range atks {
			if !blocked[j] {
				total += gs.PowerOf(a)
			}
		}
		if total > worst {
			worst = total
		}
	}
	return worst
}

// keepCounterattackBlockers trims attackers so the counterattack is not
// lethal when keeping creatures home would prevent that: while the chosen
// attack leaves lethal damage coming back but staying home would not, it
// keeps home the weakest attacker whose block lowers that damage. Attackers
// with vigilance block anyway and are never trimmed.
func keepCounterattackBlockers(gs *gameengine.GameState, seatIdx int, attackers []*gameengine.Permanent) []*gameengine.Permanent {
	if len(attackers) == 0 || seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return attackers
	}
	life := gs.Seats[seatIdx].Life
	if life <= 0 || counterattackDamage(gs, seatIdx, nil) < life {
		return attackers // even unblocked, the counterattack is not lethal
	}
	var all []*gameengine.Permanent
	for _, p := range gs.Seats[seatIdx].Battlefield {
		if p != nil && p.IsCreature() && !p.Tapped {
			all = append(all, p)
		}
	}
	if counterattackDamage(gs, seatIdx, all) >= life {
		// Under a lethal threat even with everything home. Opponents
		// rarely swing with everything, and a chip attack doesn't change
		// the race, while a blocker cuts the damage that does come (MAS
		// full games, left_open: same-151, a lone 1/1 attacked at 9 life
		// into a board of 31 power, then died to 1 damage it could have
		// blocked). Keep home every attacker that can block one of the
		// worst opponent's creatures; vigilance attackers block anyway.
		var kept []*gameengine.Permanent
		for _, a := range attackers {
			if gs.HasKeywordOf(a, "vigilance") || !canBlockWorstOpponent(gs, seatIdx, a) {
				kept = append(kept, a)
			}
		}
		return kept
	}
	sending := map[*gameengine.Permanent]bool{}
	for _, a := range attackers {
		sending[a] = true
	}
	homeOf := func() []*gameengine.Permanent {
		var home []*gameengine.Permanent
		for _, p := range all {
			if !sending[p] || gs.HasKeywordOf(p, "vigilance") {
				home = append(home, p)
			}
		}
		return home
	}
	dmg := counterattackDamage(gs, seatIdx, homeOf())
	for dmg >= life {
		best, bestDmg := -1, dmg
		for i, a := range attackers {
			if !sending[a] || gs.HasKeywordOf(a, "vigilance") {
				continue
			}
			sending[a] = false
			d := counterattackDamage(gs, seatIdx, homeOf())
			sending[a] = true
			if d < bestDmg || (best >= 0 && d == bestDmg && gs.PowerOf(a) < gs.PowerOf(attackers[best])) {
				best, bestDmg = i, d
			}
		}
		if best < 0 {
			break
		}
		sending[attackers[best]] = false
		dmg = bestDmg
	}
	var kept []*gameengine.Permanent
	for _, a := range attackers {
		if sending[a] {
			kept = append(kept, a)
		}
	}
	return kept
}

// canBlockWorstOpponent: b could block one of the creatures of the
// opponent with the most power.
func canBlockWorstOpponent(gs *gameengine.GameState, seatIdx int, b *gameengine.Permanent) bool {
	worst, worstPow := -1, 0
	for i, s := range gs.Seats {
		if i == seatIdx || s == nil || s.Lost || s.LeftGame {
			continue
		}
		pw := 0
		for _, p := range s.Battlefield {
			if p != nil && p.IsCreature() {
				pw += gs.PowerOf(p)
			}
		}
		if pw > worstPow {
			worst, worstPow = i, pw
		}
	}
	if worst < 0 {
		return false
	}
	for _, p := range gs.Seats[worst].Battlefield {
		if p != nil && p.IsCreature() && gs.PowerOf(p) > 0 && gameengine.CanBlockGS(gs, p, b) {
			return true
		}
	}
	return false
}
