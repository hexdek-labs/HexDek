package gameengine

// queueAnnouncedCrime records one crime for a completed announcement. The
// effects which trigger from that crime wait for the next priority window.
func queueAnnouncedCrime(gs *GameState, item *StackItem) {
	if item.IsCopy || len(item.Targets) == 0 {
		return
	}
	// Capture the watchers without resolving them from inside a stack push.
	BeginTriggerBatch(gs)
	defer func() { gs.triggerBatchDepth-- }()
	FireCrimeIfTargetingOpponent(gs, item.Controller, itemName(item), item.Targets)
}

// placeTriggersBeforePriority puts waiting triggers on the stack without
// resolving them. A trigger with targets can generate another pending batch.
func placeTriggersBeforePriority(gs *GameState) {
	if gs.triggerBatchDepth != 0 || gs.Flags["_resolve_frame_depth"] != 0 {
		return
	}
	releaseHeldGroupTriggers(gs)
	for batch := 0; len(gs.pendingTriggers) != 0; batch++ {
		if gs.Flags["ended"] == 1 {
			gs.pendingTriggers = nil
			return
		}
		if batch >= maxStackDrainIterations {
			LogLoopGuardFired(gs, "trigger_placement_cap", map[string]interface{}{"cap": maxStackDrainIterations})
			gs.pendingTriggers = nil
			EndGameAsLoopDraw(gs, "trigger_placement_cap")
			return
		}
		waiting := gs.pendingTriggers
		gs.pendingTriggers = nil
		PushSimultaneousTriggers(gs, waiting)
	}
}
