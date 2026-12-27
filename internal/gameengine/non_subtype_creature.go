package gameengine

import (
	"github.com/hexdek/hexdek/internal/gameast"
	"strings"
)

// IsCreatureWithoutSubtype is the common predicate for effects that say
// non-<creature subtype> creatures. A noncreature never qualifies, even
// though it lacks the subtype. Use the layer-effective creature and subtype
// queries, with the existing changeling recognition (CR 205.3m, 613.1d).
// The layer engine's separate changeling/type-changing interactions still
// require their own verification; this predicate does not change layers.
func IsCreatureWithoutSubtype(gs *GameState, p *Permanent, subtype string) bool {
	if gs == nil || p == nil || p.Card == nil || p.PhasedOut || !gs.IsCreatureOf(p) {
		return false
	}
	if gs.HasSubtypeOf(p, subtype) {
		return false
	}
	// Older synthetic fixtures lack a printed type line; their Types list
	// carries both types and subtypes. Real corpus cards have a type line.
	if p.Card.TypeLine == "" && !IsFaceDown(p) && gs.HasTypeOf(p, subtype) {
		return false
	}
	if isCreatureTypeWord(subtype) && ((!IsFaceDown(p) && permIsChangeling(p)) || gs.HasKeywordOf(p, "changeling")) {
		return false
	}
	return true
}

// The recovered all-creature filter is deliberately a separate, exact shape.
// All other permanent filters retain their existing matching path.
func nonSubtypeMassFilter(f gameast.Filter) (string, bool) {
	if f.Base != "creature" || f.Targeted || f.Quantifier != "all" || len(f.Extra) != 1 {
		return "", false
	}
	sub, ok := strings.CutPrefix(f.Extra[0], "without_creature_type:")
	return sub, ok && isCreatureTypeWord(sub)
}

func matchesMassPermanent(gs *GameState, f gameast.Filter, p *Permanent) bool {
	if sub, ok := nonSubtypeMassFilter(f); ok {
		return IsCreatureWithoutSubtype(gs, p, sub)
	}
	return matchesPermanentIn(gs, f, p)
}
