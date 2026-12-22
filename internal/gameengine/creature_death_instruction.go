package gameengine

// CreatureDeathObserver uses the battlefield from before a group of deaths.
type CreatureDeathObserver func(gs *GameState, dying *Permanent)

func snapshotCreatureDeathObservers(gs *GameState) CreatureDeathObserver {
	if SnapshotCreatureDeathObserversHook == nil {
		return nil
	}
	return SnapshotCreatureDeathObserversHook(gs)
}

// DestroyPermanents destroys the supplied permanents in one instruction and
// returns the number removed. The usual regeneration and replacement rules
// are applied to each permanent.
func DestroyPermanents(gs *GameState, permanents []*Permanent, source *Permanent, allowRegen bool) int {
	if gs == nil || len(permanents) == 0 {
		return 0
	}
	if len(permanents) == 1 {
		if destroyPermanentImpl(gs, permanents[0], source, allowRegen, nil) {
			return 1
		}
		return 0
	}
	defer EndTriggerBatch(gs, BeginTriggerBatch(gs))
	observer := snapshotCreatureDeathObservers(gs)
	destroyed := 0
	for _, perm := range permanents {
		if destroyPermanentImpl(gs, perm, source, allowRegen, observer) {
			destroyed++
		}
	}
	return destroyed
}
