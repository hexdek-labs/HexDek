package per_card

import (
	"sort"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerTheOzolith wires The Ozolith (#1 non-chosen-type entry on the
// live parser-gap list after the ETB-ownership fixes: 113,830 obs).
//
// Oracle text:
//
//	Whenever a creature you control leaves the battlefield, if it had
//	counters on it, put those counters on The Ozolith.
//	At the beginning of combat on your turn, if The Ozolith has counters
//	on it, you may move all counters from The Ozolith onto target
//	creature.
//
// The parser leaves the begin-combat clause as an unresolvable
// conditional_effect (a parser_gap every combat) and the leave clause as
// a Conditional whose CounterMod reads counter_kind "those" with count 1;
// its ally_leaves event had no dispatcher, so the first clause never ran
// either. Both are per_card here: combat_begin is owned via the
// begin-combat ownership gate, and permanent_ltb carries the leaving
// permanent with its counters still on it (last known information).
func registerTheOzolith(r *Registry) {
	r.OnTrigger("The Ozolith", "permanent_ltb", theOzolithCreatureLeaves)
	r.OnTrigger("The Ozolith", "combat_begin", theOzolithCombatBegin)
}

// sortedCounterKinds returns the kinds with a positive count, in a stable
// order (map iteration is randomized; the order is observable through
// counter_placed triggers).
func sortedCounterKinds(counters map[string]int) []string {
	var kinds []string
	for k, n := range counters {
		if n > 0 {
			kinds = append(kinds, k)
		}
	}
	sort.Strings(kinds)
	return kinds
}

func theOzolithCreatureLeaves(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "the_ozolith_collect"
	if gs == nil || perm == nil || ctx == nil {
		return
	}
	left, _ := ctx["perm"].(*gameengine.Permanent)
	if left == nil || left == perm || left.Card == nil {
		return
	}
	if left.Controller != perm.Controller || !left.IsCreature() {
		return
	}
	kinds := sortedCounterKinds(left.Counters)
	if len(kinds) == 0 {
		return
	}
	moved := map[string]interface{}{}
	for _, k := range kinds {
		if n := gameengine.PutCountersTriggered(gs, perm, k, left.Counters[k], perm); n > 0 {
			moved[k] = n
		}
	}
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat": perm.Controller, "from": left.Card.DisplayName(), "counters": moved,
	})
}

func theOzolithCombatBegin(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "the_ozolith_move"
	if gs == nil || perm == nil || ctx == nil {
		return
	}
	active, ok := ctx["active_seat"].(int)
	if !ok || active != perm.Controller {
		return
	}
	kinds := sortedCounterKinds(perm.Counters)
	if len(kinds) == 0 {
		return
	}
	target := theOzolithPickTarget(gs, perm)
	if target == nil {
		// "you may" — no legal target worth it: keep the counters.
		return
	}
	moved := map[string]interface{}{}
	for _, k := range kinds {
		n := perm.Counters[k]
		perm.AddCounter(k, -n)
		// CR 122.5: moving = remove from the first object, put onto the
		// second; the put goes through the doubler / counter_placed path.
		if placed := gameengine.PutCountersTriggered(gs, target, k, n, perm); placed > 0 {
			moved[k] = placed
		}
	}
	gs.InvalidateCharacteristicsCache()
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat": perm.Controller, "target": target.Card.DisplayName(), "counters": moved,
	})
}

// theOzolithPickTarget chooses where to move the stored counters. Net
// beneficial counters (+1/+1 outnumber -1/-1) go on the controller's best
// attacker (untapped, not summoning sick, highest power); net harmful
// ones go on the opponent creature with the highest power. Returns nil
// when no suitable creature exists.
func theOzolithPickTarget(gs *gameengine.GameState, oz *gameengine.Permanent) *gameengine.Permanent {
	harmful := oz.Counters["-1/-1"] > oz.Counters["+1/+1"]
	var best *gameengine.Permanent
	bestScore := -1 << 30
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range s.Battlefield {
			if p == nil || p.Card == nil || p == oz || !gs.IsCreatureOf(p) {
				continue
			}
			own := p.Controller == oz.Controller
			if own == harmful {
				continue
			}
			// "target creature" — hexproof / shroud / protection.
			if !gameengine.CanBeTargetedByCombat(gs, p, oz.Controller, oz.Card) {
				continue
			}
			score := gs.PowerOf(p) * 2
			if own && !p.Tapped && !p.SummoningSick {
				score += 100
			}
			if score > bestScore {
				best, bestScore = p, score
			}
		}
	}
	return best
}
