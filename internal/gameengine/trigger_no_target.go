package gameengine

// trigger_no_target.go — CR 603.3d: "If a choice is required when the
// triggered ability goes on the stack but no legal choices can be made
// for it, ... the ability is removed from the stack."
//
// The target shapes checked are the ones the resolution fizzle gate
// already trusts (requiredTargetFilter) plus a targeted single-creature
// Buff / GrantAbility ("target creature you control gets +2/+2": Rhonas's
// Monument). A Buff or grant whose filter isn't marked targeted is left
// alone: those include parser shapes that fall back to the source.

func triggerHasNoLegalTarget(gs *GameState, src *Permanent, item *StackItem) bool {
	if gs == nil || src == nil || item == nil || item.Effect == nil {
		return false
	}
	f, ok := announceTargetFilter(item)
	if !ok || !f.Targeted {
		return false
	}
	switch normalizeBase(f.Base) {
	case "creature", "artifact", "enchantment", "land", "planeswalker", "permanent",
		"nonland permanent", "artifact or creature", "artifact or enchantment",
		"creature or planeswalker":
	default:
		// Players, spells, cards in zones and odd parser bases: not
		// checked here.
		return false
	}
	return len(PickTarget(gs, src, f)) == 0
}
