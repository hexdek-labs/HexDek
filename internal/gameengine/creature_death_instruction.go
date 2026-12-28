package gameengine

// Simultaneous leave-the-battlefield events (CR 603.10a).
//
// Permanents that leave the battlefield in one event — a board wipe, the
// creatures state-based actions put into graveyards together (CR 704.3),
// "sacrifice all" — all see each other leave: leaves-the-battlefield
// abilities "look back in time" (CR 603.10, 603.10a), so a watcher that
// leaves in the same event still triggers for every other permanent leaving
// with it. The 603.10a example: an artifact with "Whenever a creature dies,
// you gain 1 life" and two creatures are destroyed by one spell, and the
// ability triggers twice. The engine moves such a group one permanent at a time, so
// a watcher moved early would no longer be on the battlefield when the later
// deaths are announced. BeginLeaveGroup opens such an event: every
// permanent removed from the battlefield while it is open is remembered,
// and the trigger dispatchers (per-card and AST observers) keep offering
// each leave-the-battlefield event to those departed permanents, with their
// last known information, until the group closes.

// BeginLeaveGroup opens a simultaneous leave-the-battlefield event and
// returns the function that closes it. Groups nest; the outermost one
// owns the departures.
func BeginLeaveGroup(gs *GameState) func() {
	if gs == nil {
		return func() {}
	}
	beginLeaveGroup(gs)
	return func() { endLeaveGroup(gs) }
}

// beginLeaveGroup / endLeaveGroup are the allocation-free pair the hot
// paths (every state-based action check) use.
func beginLeaveGroup(gs *GameState) {
	gs.leaveGroupDepth++
}

func endLeaveGroup(gs *GameState) {
	gs.leaveGroupDepth--
	if gs.leaveGroupDepth <= 0 {
		gs.leaveGroupDepth = 0
		if len(gs.leaveGroupLeft) > 0 {
			clear(gs.leaveGroupLeft)
			gs.leaveGroupLeft = gs.leaveGroupLeft[:0]
		}
	}
}

// noteLeaveGroupDeparture records a permanent leaving the battlefield
// while a group is open.
func noteLeaveGroupDeparture(gs *GameState, p *Permanent) {
	if gs.leaveGroupDepth > 0 && p != nil {
		gs.leaveGroupLeft = append(gs.leaveGroupLeft, p)
	}
}

// LeaveGroupDeparted returns the permanents that left the battlefield in
// the open simultaneous event and are not back on a battlefield. They are
// the watchers whose leave-the-battlefield abilities still see the rest of
// the event (CR 603.10a). Nil when no group is open.
func LeaveGroupDeparted(gs *GameState) []*Permanent {
	if gs == nil || gs.leaveGroupDepth == 0 || len(gs.leaveGroupLeft) == 0 {
		return nil
	}
	var out []*Permanent
	for _, p := range gs.leaveGroupLeft {
		if p == nil || onSomeBattlefield(gs, p) {
			continue
		}
		dup := false
		for _, q := range out {
			if q == p {
				dup = true
				break
			}
		}
		if !dup {
			out = append(out, p)
		}
	}
	return out
}

func onSomeBattlefield(gs *GameState, p *Permanent) bool {
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, q := range s.Battlefield {
			if q == p {
				return true
			}
		}
	}
	return false
}

// DestroyPermanents destroys the supplied permanents in one instruction and
// returns the number removed. The usual regeneration and replacement rules
// are applied to each permanent. They are destroyed simultaneously, so each
// one's leave-the-battlefield abilities see all the others (CR 603.10a).
func DestroyPermanents(gs *GameState, permanents []*Permanent, source *Permanent, allowRegen bool) int {
	if gs == nil || len(permanents) == 0 {
		return 0
	}
	if len(permanents) == 1 {
		if destroyPermanentImpl(gs, permanents[0], source, allowRegen) {
			return 1
		}
		return 0
	}
	defer EndTriggerBatch(gs, BeginTriggerBatch(gs))
	beginLeaveGroup(gs)
	defer endLeaveGroup(gs)
	destroyed := 0
	for _, perm := range permanents {
		if destroyPermanentImpl(gs, perm, source, allowRegen) {
			destroyed++
		}
	}
	return destroyed
}
