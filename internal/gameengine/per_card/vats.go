package per_card

import (
	"sort"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// vats.go — V.A.T.S. ({2}{B}{B} instant, split second):
//
//	Choose any number of target creatures with equal toughness. Destroy
//	the chosen creatures.
//
// The export turned the choice into a parsed_effect_residual and the
// destroy into a destroy_chosen_set kind nothing handles, so it resolved
// doing nothing (tape r9 g802 #1538-1544, r10 g906 #294-300).
//
// Announced targets (all with one toughness) are used when present.
// Otherwise the policy picks: group the targetable creatures your
// opponents control by toughness and take the group with the most total
// power (ties: more creatures); all of that toughness are destroyed. Your
// own creatures are never chosen.
func init() {
	registerVATS(Global())
	AddResetHook(registerVATS)
}

func registerVATS(r *Registry) {
	r.OnResolve("V.A.T.S.", vatsResolve)
}

func vatsResolve(gs *gameengine.GameState, item *gameengine.StackItem) {
	const slug = "vats"
	if gs == nil || item == nil {
		return
	}
	seat := item.Controller
	var chosen []*gameengine.Permanent
	announced := false
	for _, t := range item.Targets {
		if t.Kind != gameengine.TargetKindPermanent || t.Permanent == nil {
			continue
		}
		announced = true
		if announcedPermStillOnBattlefield(gs, t.Permanent) && t.Permanent.IsCreature() {
			chosen = append(chosen, t.Permanent)
		}
	}
	if announced {
		// "With equal toughness": a target whose toughness no longer
		// matches the others' is illegal on resolution (CR 608.2b); keep
		// the toughness most of them share.
		chosen = vatsLargestToughnessGroup(gs, chosen)
	} else {
		groups := map[int][]*gameengine.Permanent{}
		for _, opp := range gs.Opponents(seat) {
			s := gs.Seats[opp]
			if s == nil || s.Lost {
				continue
			}
			for _, p := range s.Battlefield {
				if p == nil || !p.IsCreature() || p.PhasedOut || !gameengine.CanBeTargetedBy(gs, p, seat) {
					continue
				}
				tough := gs.ToughnessOf(p)
				groups[tough] = append(groups[tough], p)
			}
		}
		// Sorted toughness keys keep a tie deterministic (lowest wins).
		keys := make([]int, 0, len(groups))
		for k := range groups {
			keys = append(keys, k)
		}
		sort.Ints(keys)
		bestPow, bestN := -1, 0
		for _, k := range keys {
			g := groups[k]
			pow := 0
			for _, p := range g {
				pow += gs.PowerOf(p)
			}
			if pow > bestPow || (pow == bestPow && len(g) > bestN) {
				bestPow, bestN, chosen = pow, len(g), g
			}
		}
	}
	if len(chosen) == 0 {
		emitFail(gs, slug, "V.A.T.S.", "no_creatures_chosen", map[string]interface{}{"seat": seat})
		return
	}
	destroyed := gameengine.DestroyPermanents(gs, chosen, nil, true)
	emit(gs, slug, "V.A.T.S.", map[string]interface{}{
		"seat":      seat,
		"chosen":    len(chosen),
		"destroyed": destroyed,
	})
}

func vatsLargestToughnessGroup(gs *gameengine.GameState, ps []*gameengine.Permanent) []*gameengine.Permanent {
	groups := map[int][]*gameengine.Permanent{}
	for _, p := range ps {
		t := gs.ToughnessOf(p)
		groups[t] = append(groups[t], p)
	}
	var best []*gameengine.Permanent
	for _, p := range ps { // first-announced order breaks ties
		g := groups[gs.ToughnessOf(p)]
		if len(g) > len(best) {
			best = g
		}
	}
	return best
}
