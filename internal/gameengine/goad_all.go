package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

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

// goadScopedTargets: "goad target creature defending player controls"
// (Goblin Racketeer, Coveted Peacock), "goad target creature that player
// controls" (Alela, Seifer, Grenzo) and "goad each creature that player
// controls" (Komainu Battle Armor, Marisi). The goad args carry no
// controller, so the goad landed on the first opponent's creature (tape
// probe lane 28: seat 0 attacked seat 3 and seat 1's creature was goaded).
// scoped=false when the resolving trigger names no such player.
func goadScopedTargets(gs *GameState, src *Permanent, args []interface{}) ([]Target, bool) {
	if gs == nil || len(gs.resolvingItems) == 0 {
		return nil, false
	}
	it := gs.resolvingItems[len(gs.resolvingItems)-1]
	if it == nil || it.Trigger == nil {
		return nil, false
	}
	raw := strings.ToLower(it.Trigger.Raw)
	seat := -1
	switch {
	case strings.Contains(raw, "defending player controls"):
		atk := src
		if atk == nil || !atk.IsAttacking() {
			atk = resolvingTriggerEventPerm(gs)
		}
		if atk == nil || !atk.IsAttacking() {
			return nil, false
		}
		d, ok := AttackerDefender(atk)
		if !ok {
			return nil, false
		}
		seat = d
	case strings.Contains(raw, "that player controls"):
		s, ok := thatPlayerEventSeat(gs)
		if !ok {
			return nil, true // the player is gone: nothing to goad
		}
		seat = s
	default:
		return nil, false
	}
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return nil, true
	}
	each := strings.Contains(raw, "goad each creature") || strings.Contains(raw, "goad all creatures")
	f := gameast.Filter{Base: "creature", Quantifier: "one", Targeted: !each}
	if len(args) > 0 {
		if af, ok := args[0].(gameast.Filter); ok {
			f = af
		} else if fp, ok := args[0].(*gameast.Filter); ok && fp != nil {
			f = *fp
		}
	}
	if f.Base == "" || f.Base == "target_creature_defender" {
		f.Base = "creature"
	}
	var out []Target
	if each {
		for _, p := range gs.Seats[seat].Battlefield {
			if p != nil && !p.PhasedOut && gs.IsCreatureOf(p) {
				out = append(out, Target{Kind: TargetKindPermanent, Permanent: p, Seat: seat})
			}
		}
		return out, true
	}
	f.Quantifier, f.Targeted = "one", true
	return PickTarget(gs, src, withControllerSeat(f, seat)), true
}
