package gameengine

// indestructible_layer_r179.go — the layer-aware indestructible guard.
//
// Permanent.IsIndestructible() (state.go) reads Flags, GrantedAbilities and
// counters. It is a method on *Permanent with no GameState, so it CANNOT
// consult the layer system — a permanent whose indestructible comes from
// its printed AST Keyword, or from a continuous effect granting the
// keyword, is invisible to it.
//
// That is a real wrong answer and not a theoretical one: a creature given
// indestructible by an anthem-style continuous effect was destroyed by
// Murder, because the destroy guard asked the layer-BLIND reader while the
// game state's own answer lives behind the layer-AWARE one.
//
// This repo has two keyword-authority APIs and they are NOT equivalent — a
// previously published claim that one is a strict superset of the other was
// proven false. Every destroy guard must ask both: the fast-path flags for
// the cases set directly (Avacyn, Thrun, Ozai set Flags["indestructible"]
// and rely on it), and the layer reader for everything the layer system
// owns.
//
// Cost: GetEffectiveCharacteristics is cached (the live grinder reports a
// ~98% characteristics-cache hit rate), and this runs per destroy attempt
// rather than per layer pass, so the ordering below puts the free check
// first and only falls through to the cached one when it fails.
func isIndestructible(gs *GameState, p *Permanent) bool {
	if p == nil {
		return false
	}
	// Flags / GrantedAbilities / counters — free, and the path the
	// per_card indestructible granters deliberately use.
	if p.IsIndestructible() {
		return true
	}
	// Printed AST keyword + anything the layer system grants.
	if gs != nil && gs.HasKeywordOf(p, "indestructible") {
		return true
	}
	return false
}
