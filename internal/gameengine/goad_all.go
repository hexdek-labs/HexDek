package gameengine

import "github.com/hexdek/hexdek/internal/gameast"

// goad_all.go — "Goad all creatures you don't control" (Disrupt Decorum)
// / "Goad all creatures your opponents control" (Fast Forward, Taunt from
// the Rampart). The goad Modification carries Filter{base creature,
// quantifier all}, and the target picker returned ONE creature (tape r14
// g1305 #1564: only Scorned Villager was goaded; the rest of S1's and
// S2's creatures were not).
//
// goadAllTargets returns every creature the source's controller doesn't
// control (phased-out ones don't exist), or nil when the args aren't an
// "all creatures" filter so the caller falls back to the single pick.

func goadAllTargets(gs *GameState, src *Permanent, args []interface{}) []Target {
	if gs == nil || len(args) == 0 {
		return nil
	}
	f, ok := args[0].(gameast.Filter)
	if !ok {
		fp, okp := args[0].(*gameast.Filter)
		if !okp || fp == nil {
			return nil
		}
		f = *fp
	}
	if f.Base != "creature" || f.Quantifier != "all" || f.YouControl {
		return nil
	}
	seat := controllerSeat(src)
	out := []Target{}
	for i, s := range gs.Seats {
		if i == seat || s == nil {
			continue
		}
		for _, p := range s.Battlefield {
			if p != nil && !p.PhasedOut && gs.IsCreatureOf(p) {
				out = append(out, Target{Kind: TargetKindPermanent, Permanent: p, Seat: i})
			}
		}
	}
	return out
}
