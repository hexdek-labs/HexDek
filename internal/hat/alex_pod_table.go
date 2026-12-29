package hat

import (
	"slices"
	"sort"
)

// TableRules are the house rules of Alex's Commander pod, followed by every
// seat that has them. HexDek's AI still judges which creatures attack; the
// rules only limit whom they attack and which opening hands are kept. A nil
// *TableRules is the default AI.
//
//   - Nobody is knocked out by attacks before round NoKnockoutBefore, unless
//     that wins the whole game on the spot. A goaded creature has to attack,
//     so it may still do it.
//   - Without a big threat, attack the player with the most life.
//   - Mulligan until the hand has KeepLands lands, then keep it, whatever the
//     other cards are. Mulligans cost what they always cost.
type TableRules struct {
	NoKnockoutBefore int
	KeepLands        int
}

func PodTableRules() *TableRules { return &TableRules{NoKnockoutBefore: 8, KeepLands: 3} }

// podRound is how many turns the players have had, this one included.
func podRound(gs *pgs) int { return gs.Flags["table_round"] }

// mayKnockOut reports whether the house rules let seat knock out one of
// several opponents now. Always true without house rules.
func (h *YggdrasilHat) mayKnockOut(gs *pgs, seat int) bool {
	return h.Table == nil || podRound(gs) >= h.Table.NoKnockoutBefore || len(gs.LivingOpponents(seat)) <= 1
}

// knockouts assigns attackers to every opponent they can knock out, weakest
// first, using as few of the hardest hitters as possible.
func knockouts(gs *pgs, seat int, attackers []*pperm) (plan map[*pperm]int, dead []int) {
	plan = map[*pperm]int{}
	opps := gs.LivingOpponents(seat)
	sort.SliceStable(opps, func(i, j int) bool { return gs.Seats[opps[i]].Life < gs.Seats[opps[j]].Life })
	for _, o := range opps {
		var able []*pperm
		for _, p := range attackers {
			if _, used := plan[p]; !used && podMayAttack(gs, p, o) {
				able = append(able, p)
			}
		}
		sort.SliceStable(able, func(i, j int) bool { return podHit(gs, able[i]) > podHit(gs, able[j]) })
		blockers := podUntapped(gs, o)
		for n := 1; n <= len(able); n++ {
			if podKills(gs, able[:n], o, blockers) {
				for _, p := range able[:n] {
					plan[p] = o
				}
				dead = append(dead, o)
				break
			}
		}
	}
	return plan, dead
}

// winsNow reports whether attackers can knock out every opponent this combat.
func winsNow(gs *pgs, seat int, attackers []*pperm) bool {
	_, dead := knockouts(gs, seat, attackers)
	return len(dead) > 0 && len(dead) == len(gs.LivingOpponents(seat))
}

// tableOrder lists defenders in the order the house rules want them attacked:
// a big threat (a runaway leader, or one who could kill this seat next turn),
// then the most life; first those p can attack without being thrown away.
func (h *YggdrasilHat) tableOrder(gs *pgs, seat int, p *pperm, defenders []int) []int {
	threat := map[int]bool{}
	for _, th := range h.assessAllThreats(gs, seat) {
		threat[th.Seat] = th.IsKingmaker || th.TurnsToKill == 1
	}
	safe := map[int]bool{}
	for _, o := range defenders {
		safe[o] = canSwingProfitably(gs, p, gs.Seats[o:o+1]) || h.Plan != nil && h.Plan.AttackWith(gs, seat, p, o) == Do
	}
	out := h.planDefenders(gs, seat, p, defenders)
	turn := func(o int) int { return (o + gs.Turn) % len(gs.Seats) } // equal life: no fixed victim
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if safe[a] != safe[b] {
			return safe[a]
		}
		if threat[a] != threat[b] {
			return threat[a]
		}
		if la, lb := gs.Seats[a].Life, gs.Seats[b].Life; la != lb {
			return la > lb
		}
		return turn(a) < turn(b)
	})
	return out
}

// tableTargets gives each chosen attacker a defender the house rules allow and
// leaves out attackers that have none.
func (h *YggdrasilHat) tableTargets(gs *pgs, seat int, attackers []*pperm) []*pperm {
	opps := gs.LivingOpponents(seat)
	plan, dead := knockouts(gs, seat, attackers)
	allowed := h.mayKnockOut(gs, seat)
	if !allowed && len(dead) < len(opps) {
		clear(plan)
		dead = nil
	}
	room := map[int]int{} // damage a player may still be dealt this combat
	for _, o := range opps {
		// Triggers often double or triple the damage after attackers are chosen.
		room[o] = (gs.Seats[o].Life - 1) / 3
	}
	fits := func(p *pperm, o int) bool {
		if allowed {
			return true
		}
		if room[o] < podHit(gs, p) || podCommanderDamage(gs, p, o, 3) >= 21 {
			return false
		}
		// Myriad copies hit everyone else.
		return !gs.HasKeywordOf(p, "myriad") || !slices.ContainsFunc(opps, func(q int) bool { return room[q] < podHit(gs, p) })
	}
	for _, p := range attackers {
		if _, used := plan[p]; used {
			continue
		}
		for _, o := range h.tableOrder(gs, seat, p, opps) {
			if (slices.Contains(dead, o) && len(dead) < len(opps)) || !podMayAttack(gs, p, o) || !fits(p, o) {
				continue
			}
			plan[p] = o
			for _, q := range opps {
				if q == o || gs.HasKeywordOf(p, "myriad") {
					room[q] -= podHit(gs, p)
				}
			}
			break
		}
	}
	h.attackPlan = plan
	return slices.DeleteFunc(slices.Clone(attackers), func(p *pperm) bool { _, ok := plan[p]; return !ok })
}

// tableTarget is the planned defender. A creature without one is forced to
// attack by an effect: it goes where it can't knock anyone out, if possible.
func (h *YggdrasilHat) tableTarget(gs *pgs, seat int, a *pperm, legal []int) int {
	if want, ok := h.attackPlan[a]; ok && slices.Contains(legal, want) {
		return want
	}
	order := h.tableOrder(gs, seat, a, legal)
	for _, o := range order {
		if gs.Seats[o].Life > podHit(gs, a) && podMayAttack(gs, a, o) {
			return o
		}
	}
	return order[0]
}
