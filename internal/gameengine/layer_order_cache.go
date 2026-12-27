package gameengine

// layer_order_cache.go — prod hang 2026-12-27 (build 25b5ffd7, 59 min).
//
// applyLayer runs the §613.8 dependency sort (DependencyOrder, an n*n
// effectDependsOn scan whose predicates can themselves compute
// characteristics) once per permanent per layer. Its input — the
// functioning continuous effects at that layer, in APNAP/timestamp order
// — does not depend on which permanent is being computed, so on a board
// with 277 layer-6 effects every GetEffectiveCharacteristics miss redid a
// 76,000-call scan, and FireConstellationTriggers asked for a keyword on
// every permanent after every token copy entered. A grinder game spent an
// hour inside one turn.
//
// The ordered result is now memoised per (layer, sublayer, active seat)
// for the current characteristics epoch — the same validity rule the
// per-permanent characteristics cache already relies on — and reused
// whenever the candidate list is identical.

type layerOrderKey struct {
	layer    int
	sublayer string
	active   int
}

type layerOrderEntry struct {
	input  []*ContinuousEffect
	output []*ContinuousEffect
}

func sameEffects(a, b []*ContinuousEffect) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// cachedDependencyOrder is DependencyOrder(candidates) memoised for the
// current epoch.
func cachedDependencyOrder(gs *GameState, layer int, sublayer string, candidates []*ContinuousEffect) []*ContinuousEffect {
	if len(candidates) <= 1 {
		return candidates
	}
	if gs.layerOrder == nil || gs.layerOrderEpoch != gs.charCacheEpoch || gs.layerOrderCacheID != gs.cacheID {
		gs.layerOrder = map[layerOrderKey]layerOrderEntry{}
		gs.layerOrderEpoch = gs.charCacheEpoch
		gs.layerOrderCacheID = gs.cacheID
	}
	key := layerOrderKey{layer: layer, sublayer: sublayer, active: gs.Active}
	if e, ok := gs.layerOrder[key]; ok && sameEffects(e.input, candidates) {
		return e.output
	}
	epoch := gs.charCacheEpoch
	in := append([]*ContinuousEffect(nil), candidates...)
	out := DependencyOrder(candidates, gs)
	// The predicates DependencyOrder calls may have invalidated the cache
	// (a nested computation that mutated state); only keep a result
	// computed wholly within one epoch.
	if gs.charCacheEpoch == epoch && gs.layerOrderEpoch == epoch {
		gs.layerOrder[key] = layerOrderEntry{input: in, output: append([]*ContinuousEffect(nil), out...)}
	}
	return out
}
