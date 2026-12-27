package outcome

import "github.com/hexdek/hexdek/internal/gameast"

// widen11.go — multi-target damage ("deals 3 damage to each of two target
// creatures", "deals 4 damage to each of X targets").
//
// astload (each_of_targets.go, #1880) reads these as one N-target filter
// (quantifier "n" / "up_to_n", Count N or X) and the engine damages EACH
// chosen target. The expectation is N times the per-target amount over
// min(N, available targets); for "any target" shapes the split between
// creatures and players is policy, so every split of that many targets is
// a legal outcome.

// multiTargetCount returns the target count of an N-target filter. multi
// is false for single-target filters (no Count, or Count 1); ok=false
// when the count can't be pinned.
func multiTargetCount(spec BoardSpec, f gameast.Filter) (c int, multi bool, ok bool) {
	if !f.Targeted || f.Count == nil || (f.Quantifier != "n" && f.Quantifier != "up_to_n") {
		return 1, false, true
	}
	v, vok := amountVal(spec, *f.Count)
	if !vok || v <= 0 {
		return 0, false, false
	}
	return v, v > 1, true
}

// scaffoldCreatureTargets is every creature on the harness board,
// the source included when it is a creature.
func scaffoldCreatureTargets(spec BoardSpec) int {
	n := spec.OppCreatures + spec.OwnCreatures
	if spec.SrcIsCreature {
		n++
	}
	return n
}

// multiAnyTargetDamage expands "N damage to each of C targets" over every
// creature/player split of min(C, creatures + 2 players) targets.
func multiAnyTargetDamage(spec BoardSpec, n, c int, prefixes []*Delta) []*Delta {
	creatures := scaffoldCreatureTargets(spec)
	t := c
	if t > creatures+2 {
		t = creatures + 2
	}
	var out []*Delta
	for _, pre := range prefixes {
		lo := t - 2
		if lo < 0 {
			lo = 0
		}
		for j := lo; j <= t && j <= creatures; j++ {
			d := pre.clone()
			d.MarkedDamage += j * n
			switch t - j {
			case 1:
				d.LifeBySeat[spec.Opponent] -= n
			case 2:
				d.LifeBySeat[spec.Opponent] -= n
				d.LifeBySeat[spec.Controller] -= n
			}
			out = append(out, d)
		}
	}
	return out
}
