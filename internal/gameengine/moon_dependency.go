package gameengine

// moon_dependency.go — CR 613.8a dependency between a moon (Blood Moon,
// Magus of the Moon: "Nonbasic lands are Mountains") and a layer-4 effect
// that a nonbasic land itself generates (Urborg, Tomb of Yawgmoth: "each
// land is a Swamp"; Yavimaya, Cradle of Growth: "each land is a Forest").
//
// Both are layer-4 type-changing effects, but the moon changes whether the
// land's ability exists at all (a land whose subtype is set to Mountain
// loses its rules-text abilities, CR 305.7), so the land's effect depends
// on the moon and is applied after it — by which time it is gone. The
// order of the two timestamps does not matter. Before this the engine
// applied both by timestamp, so Urborg made every land a Swamp and
// Yavimaya made every land a Forest under Blood Moon.

// landAbilityStrippedByMoon reports whether an active moon effect turns
// src (a nonbasic land) into a Mountain, which removes the ability that
// generates src's own continuous effects.
func landAbilityStrippedByMoon(gs *GameState, src *Permanent) bool {
	if gs == nil || !gs.moonSeen || src == nil {
		return false
	}
	for _, ce := range gs.ContinuousEffects {
		if ce == nil || !ce.StripsNonbasicLandAbilities || ce.SourcePerm == src || ce.Predicate == nil {
			continue
		}
		if ce.Predicate(gs, src) {
			return true
		}
	}
	return false
}
