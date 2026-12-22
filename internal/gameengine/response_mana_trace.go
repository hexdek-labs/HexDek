package gameengine

import "strconv"

type responseManaTrace struct {
	before ColoredManaPool
	estimate ColoredManaEstimate
	sources []string
	attemptedSources []string
	attemptedPips []int
	attemptedApplied []bool
}

func (trace *responseManaTrace) record(source string, pips int, applied bool) {
	trace.attemptedSources = append(trace.attemptedSources, source)
	trace.attemptedPips = append(trace.attemptedPips, pips)
	trace.attemptedApplied = append(trace.attemptedApplied, applied)
}

// addDetails uses the scalar and list types retained by the gameplay evidence
// exporter. Attempt lists have matching indices and remain empty arrays when
// no mana ability was attempted.
func (trace *responseManaTrace) addDetails(details map[string]interface{}) {
	pool := trace.before
	details["mana_slots"] = []string{"W", "U", "B", "R", "G", "C", "any"}
	details["floating_before"] = []int{pool.W, pool.U, pool.B, pool.R, pool.G, pool.C, pool.Any}
	restricted := make([][]string, 0, len(pool.Restricted))
	for _, mana := range pool.Restricted {
		restricted = append(restricted, []string{mana.Color, strconv.Itoa(mana.Amount), mana.Restriction, mana.Source})
	}
	details["floating_restricted_before"] = restricted
	details["colored_estimate_before"] = append(trace.estimate.Fixed[:6:6], trace.estimate.Any)
	flexMasks := make([]int, 0, len(trace.estimate.Flex))
	for _, mask := range trace.estimate.Flex {
		flexMasks = append(flexMasks, int(mask))
	}
	details["colored_estimate_flex_masks"] = flexMasks
	details["untapped_candidates"] = trace.sources
	details["attempted_sources"] = append([]string{}, trace.attemptedSources...)
	details["attempted_source_pips"] = append([]int{}, trace.attemptedPips...)
	details["attempted_source_applied"] = append([]bool{}, trace.attemptedApplied...)
}

func responseManaSourceNames(seat *Seat) []string {
	names := []string{}
	for _, permanent := range seat.Battlefield {
		if permanent == nil || permanent.Card == nil || permanent.Tapped || permanent.PhasedOut {
			continue
		}
		if permanent.IsLand() || (IsArtifactOnly(permanent) && !ArtifactHasDestructiveCost(permanent)) ||
			(permanent.IsCreature() && !permanent.SummoningSick) {
			names = append(names, permanent.Card.DisplayName())
		}
	}
	return names
}
