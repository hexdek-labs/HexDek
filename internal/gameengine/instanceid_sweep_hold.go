package gameengine

// instanceid_sweep_hold.go — the orphan sweep never runs mid-operation
// (#1716 / #1642).
//
// SweepOrphanedInstanceIDs ceases every minted card it can't find in a
// zone. It runs at game end and at each seat elimination, and both can be
// reached from inside an operation that holds a card in no zone: a zone
// change between leaving its old zone and being placed in its new one, a
// per-card handler that takes a card out and puts it back later, a spell
// between leaving the stack and its destination. Each such window was
// patched one at a time (ResolvingCards, the cast-transit window) and prod
// kept finding new ones: a Fleshbag Marauder ceased "after the game had
// ended" with its last move exile->stack, then found in the graveyard; a
// Plains ceased mid-combat-damage with no zone move recorded, then found on
// the battlefield. The resurrection pass would un-cease both, but only at
// the next sweep, and the post-game census runs first.
//
// Instead of enumerating windows, the operations that can hold a card in
// transit (zone changes, per-card trigger dispatch, stack resolution and
// casting) open a hold. A sweep requested under a hold is deferred and
// runs once the outermost hold closes, when every in-flight card has
// landed somewhere.

// beginSweepHold opens a hold; pair with endSweepHold.
func beginSweepHold(gs *GameState) {
	if gs != nil {
		gs.sweepHold++
	}
}

// endSweepHold closes a hold and runs a deferred sweep once none is open.
func endSweepHold(gs *GameState) {
	if gs == nil || gs.sweepHold <= 0 {
		return
	}
	gs.sweepHold--
	if gs.sweepHold == 0 && gs.orphanSweepPending {
		gs.orphanSweepPending = false
		SweepOrphanedInstanceIDs(gs)
	}
}
