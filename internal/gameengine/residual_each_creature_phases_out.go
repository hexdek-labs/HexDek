package gameengine

import "strings"

// residual_each_creature_phases_out.go — "If this spell was kicked, each
// creature target player controls phases out instead." (Galadriel's
// Dismissal; tape r13 g1202 #1806: the kicker was paid and only the one
// targeted creature phased out, logged if_intervening_tail resolved=false).
//
// The target player is the controller of the creature the spell targeted
// (the player the caster aimed it at); with no such creature, the opponent
// who controls the most creatures.

func resolveEachCreatureTargetPlayerPhasesOut(gs *GameState, src *Permanent, raw string) bool {
	s := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), ".")
	if s != "each creature target player controls phases out instead" && s != "each creature target player controls phases out" {
		return false
	}
	seat := -1
	if gs != nil && len(gs.resolvingItems) > 0 {
		if it := gs.resolvingItems[len(gs.resolvingItems)-1]; it != nil {
			for _, t := range it.Targets {
				if t.Kind == TargetKindPermanent && t.Permanent != nil {
					seat = t.Permanent.Controller
					break
				}
				if t.Kind == TargetKindSeat {
					seat = t.Seat
					break
				}
			}
		}
	}
	if seat < 0 {
		best := -1
		for _, opp := range gs.LivingOpponents(controllerSeat(src)) {
			n := 0
			for _, p := range gs.Seats[opp].Battlefield {
				if p != nil && p.IsCreature() && !p.PhasedOut {
					n++
				}
			}
			if n > best {
				best, seat = n, opp
			}
		}
	}
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	var creatures []*Permanent
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.IsCreature() && !p.PhasedOut {
			creatures = append(creatures, p)
		}
	}
	for _, p := range creatures {
		PhaseOut(gs, p)
	}
	gs.LogEvent(Event{Kind: "phase_out_all", Seat: seat, Source: sourceName(src), Amount: len(creatures)})
	return true
}
