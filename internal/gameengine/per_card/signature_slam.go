package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// signature_slam.go — Signature Slam ({2}{G} instant):
//
//	Put a +1/+1 counter on target creature you control, then each modified
//	creature you control deals damage equal to its power to target creature
//	you don't control.
//
// The export kept only the counter (a CounterMod); the damage half was
// dropped, so the spell put a counter and dealt nothing (tape r9 g806
// #360-365: Rafiq got the counter, no damage event). The counter target is
// the announced one; the export has no second target, so the creature you
// don't control is an announced one when present, else the policy pick
// (the opponent creature with the highest power that can be targeted).
func init() {
	registerSignatureSlam(Global())
	AddResetHook(registerSignatureSlam)
}

func registerSignatureSlam(r *Registry) {
	r.OnResolve("Signature Slam", signatureSlamResolve)
}

func signatureSlamResolve(gs *gameengine.GameState, item *gameengine.StackItem) {
	const slug = "signature_slam"
	if gs == nil || item == nil {
		return
	}
	seat := item.Controller
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return
	}
	var mine, theirs *gameengine.Permanent
	announcedMine := false
	for _, t := range item.Targets {
		if t.Kind != gameengine.TargetKindPermanent || t.Permanent == nil {
			continue
		}
		p := t.Permanent
		alive := announcedPermStillOnBattlefield(gs, p) && p.IsCreature()
		if p.Controller == seat && !announcedMine {
			announcedMine = true
			if alive {
				mine = p
			}
		} else if p.Controller != seat && theirs == nil && alive {
			theirs = p
		}
	}
	if !announcedMine {
		for _, p := range gs.Seats[seat].Battlefield {
			if p != nil && p.IsCreature() && !p.PhasedOut && (mine == nil || gs.PowerOf(p) > gs.PowerOf(mine)) {
				mine = p
			}
		}
	}
	if mine != nil {
		gameengine.PutCountersTriggered(gs, mine, "+1/+1", 1, nil)
	}
	if theirs == nil {
		for _, s := range gs.Seats {
			if s == nil {
				continue
			}
			for _, p := range s.Battlefield {
				if p == nil || p.Controller == seat || !p.IsCreature() || p.PhasedOut ||
					!gameengine.CanBeTargetedBy(gs, p, seat) {
					continue
				}
				if theirs == nil || gs.PowerOf(p) > gs.PowerOf(theirs) {
					theirs = p
				}
			}
		}
	}
	if theirs == nil {
		emitFail(gs, slug, "Signature Slam", "no_creature_you_dont_control", map[string]interface{}{"seat": seat})
		return
	}
	// Powers are read when the damage is dealt, all at once: snapshot the
	// modified creatures and their powers first.
	type hit struct {
		src *gameengine.Permanent
		pow int
	}
	var hits []hit
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.IsCreature() && !p.PhasedOut && gameengine.PermanentIsModified(gs, p) {
			hits = append(hits, hit{p, gs.PowerOf(p)})
		}
	}
	total := 0
	for _, h := range hits {
		gameengine.DealDamageByPermanent(gs, h.src, theirs, h.pow)
		if h.pow > 0 {
			total += h.pow
		}
	}
	emit(gs, slug, "Signature Slam", map[string]interface{}{
		"seat":     seat,
		"target":   theirs.Card.DisplayName(),
		"modified": len(hits),
		"damage":   total,
	})
}
