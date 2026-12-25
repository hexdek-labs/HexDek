package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Ripples of Potential — {1}{U} Instant.
//
//	Proliferate, then choose any number of permanents you control that
//	had a counter put on them this way. Those permanents phase out.
//
// Both sentences parsed to parsed_effect_residual nodes that nothing
// executes, so the spell resolved doing nothing — no proliferate even
// with +1/+1 counters on the board (tape r6 g501 #1333-1339).
//
// Policy: proliferate greedily (the engine's standard choice). Phasing
// your own permanents out is protection, so do it only when an
// opponent's spell or ability is still on the stack under this one (the
// spell was cast in response); otherwise choose none, which is legal.
func init() {
	registerRipplesOfPotential(Global())
	AddResetHook(registerRipplesOfPotential)
}

func registerRipplesOfPotential(r *Registry) {
	r.OnResolve("Ripples of Potential", ripplesOfPotentialResolve)
}

func ripplesOfPotentialResolve(gs *gameengine.GameState, item *gameengine.StackItem) {
	const slug = "ripples_of_potential"
	if gs == nil || item == nil {
		return
	}
	seat := item.Controller
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return
	}

	// Snapshot counter totals on our permanents to see which got one.
	before := map[*gameengine.Permanent]int{}
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil {
			before[p] = ripplesCounterTotal(p)
		}
	}
	placed, _ := gameengine.Proliferate(gs, seat, gameengine.BuildGreedyProliferateTargets(gs, seat))

	var grew []*gameengine.Permanent
	for _, p := range gs.Seats[seat].Battlefield {
		if n, ok := before[p]; ok && ripplesCounterTotal(p) > n {
			grew = append(grew, p)
		}
	}

	threatened := false
	for _, si := range gs.Stack {
		if si != nil && si.Controller != seat {
			threatened = true
			break
		}
	}
	var phased []string
	if threatened {
		for _, p := range grew {
			if !p.PhasedOut {
				gameengine.PhaseOut(gs, p)
				phased = append(phased, p.Card.DisplayName())
			}
		}
	}
	emit(gs, slug, "Ripples of Potential", map[string]interface{}{
		"seat":       seat,
		"counters":   placed,
		"grew":       len(grew),
		"phased_out": phased,
	})
}

func ripplesCounterTotal(p *gameengine.Permanent) int {
	n := 0
	for _, v := range p.Counters {
		if v > 0 {
			n += v
		}
	}
	return n
}
