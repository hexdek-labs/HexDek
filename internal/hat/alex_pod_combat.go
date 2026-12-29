package hat

import (
	"sort"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// alex_pod_combat.go: combat arithmetic shared by the house rules and the
// deck plans.

type (
	pgs   = gameengine.GameState
	pperm = gameengine.Permanent
)

func hasDoubleStrike(gs *pgs, p *pperm) bool { return gs.HasKeywordOf(p, "double strike") }

func podHit(gs *pgs, p *pperm) int {
	n := gs.PowerOf(p)
	if n < 0 {
		n = 0
	}
	if hasDoubleStrike(gs, p) {
		n *= 2
	}
	return n
}

func podCreatures(gs *pgs, seat int, keep func(*pperm) bool) (out []*pperm) {
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.IsCreature() && !p.PhasedOut && (keep == nil || keep(p)) {
			out = append(out, p)
		}
	}
	return
}

func podUntapped(gs *pgs, seat int) []*pperm {
	return podCreatures(gs, seat, func(p *pperm) bool { return !p.Tapped })
}

// podThrough is the damage attackers deal to a player who blocks the hardest
// hitters first, and which attackers got through.
func podThrough(gs *pgs, attackers, blockers []*pperm) (dmg int, free []*pperm) {
	as := append([]*pperm(nil), attackers...)
	sort.SliceStable(as, func(i, j int) bool { return podHit(gs, as[i]) > podHit(gs, as[j]) })
	used := map[*pperm]bool{}
	for _, a := range as {
		need := 1
		if gs.HasKeywordOf(a, "menace") {
			need = 2
		}
		var bs []*pperm
		for _, b := range blockers {
			if !used[b] && len(bs) < need && gameengine.CanBlockGS(gs, a, b) {
				bs = append(bs, b)
			}
		}
		if len(bs) < need {
			dmg += podHit(gs, a)
			free = append(free, a)
			continue
		}
		over := gs.PowerOf(a)
		for _, b := range bs {
			used[b] = true
			over -= gs.ToughnessOf(b) - b.MarkedDamage
		}
		if over > 0 && gs.HasKeywordOf(a, "trample") {
			dmg += over
		}
	}
	return
}

// podKills reports whether attackers would knock the seat out through its
// blocks: by life, or by 21 damage from one commander.
func podKills(gs *pgs, attackers []*pperm, seat int, blockers []*pperm) bool {
	dmg, free := podThrough(gs, attackers, blockers)
	if dmg >= gs.Seats[seat].Life {
		return true
	}
	for _, a := range free {
		if podCommanderLethal(gs, a, seat) {
			return true
		}
	}
	return false
}

// podCommanderDamage is the commander damage the seat would have taken from a
// after hits more hits; 0 if a is no commander.
func podCommanderDamage(gs *pgs, a *pperm, seat, hits int) int {
	if !gs.CommanderFormat || !gameengine.IsCommanderCard(gs, a.Owner, a.Card) {
		return 0
	}
	n := hits * podHit(gs, a)
	if by := gs.Seats[seat].CommanderDamage[a.Owner]; by != nil {
		n += by[a.Card.DisplayName()]
	}
	return n
}

func podCommanderLethal(gs *pgs, a *pperm, seat int) bool {
	return podCommanderDamage(gs, a, seat, 1) >= 21
}

func podMayAttack(gs *pgs, p *pperm, seat int) bool {
	return p.Flags[gameengine.CantAttackSeatFlag(seat)] == 0 && !gameengine.IsGoadedBy(p, seat, gs.Turn)
}
