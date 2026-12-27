package gameengine

import "sort"

// canonicalGrantedKeywordOrder makes the layer-6 keyword list independent
// of the order the grants were applied in. Layer-6 effects only append a
// keyword or filter the list (keeping relative order), so the result is
// the surviving base keywords in base order followed by the keywords layer
// 6 added. Those additions are put in name order. Two grants applied in a
// different order used to give the same set in a different order
// ("[flying annihilator evoke trample haste] vs [flying annihilator evoke
// haste trample]" on Nulldrifter), which the LayerIdempotency invariant
// reported on prod. A keyword is a presence check, so the order carries
// no meaning; exalted keeps every instance.
//
// Allocates only when the additions are out of order.
func canonicalGrantedKeywordOrder(base, got []string) []string {
	j := 0
	start := len(got)
	for i, k := range got {
		for j < len(base) && base[j] != k {
			j++
		}
		if j == len(base) {
			start = i
			break
		}
		j++
	}
	tail := got[start:]
	if len(tail) < 2 || sort.StringsAreSorted(tail) {
		return got
	}
	out := make([]string, len(got))
	copy(out, got)
	sort.Strings(out[start:])
	return out
}
