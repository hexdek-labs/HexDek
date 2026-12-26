package per_card

import "github.com/hexdek/hexdek/internal/gameengine"

// announced_target.go — a per_card spell resolves against the target it
// announced (CR 601.2c, 608.2b), not a fresh policy pick.
//
// Beast Within (#1514) re-picked its "best" target at resolution and
// destroyed a different permanent from the one it was aimed at. Several
// other single-target removal handlers did the same (#1513 sweep). This is
// the shared form of #1514's fix.

// announcedPermanentTarget returns item's first announced permanent
// target. announced=false means nothing was announced (a lazy resolution:
// test harnesses, copies, free casts that skip announcement); p=nil with
// announced=true means the target has left the battlefield.
func announcedPermanentTarget(gs *gameengine.GameState, item *gameengine.StackItem) (p *gameengine.Permanent, announced bool) {
	if item == nil {
		return nil, false
	}
	for _, t := range item.Targets {
		if t.Kind != gameengine.TargetKindPermanent || t.Permanent == nil {
			continue
		}
		if announcedPermStillOnBattlefield(gs, t.Permanent) {
			return t.Permanent, true
		}
		return nil, true
	}
	return nil, false
}

// announcedOrPickPermanent is announcedPermanentTarget with pick() as the
// lazy-resolution fallback.
func announcedOrPickPermanent(gs *gameengine.GameState, item *gameengine.StackItem, pick func() *gameengine.Permanent) *gameengine.Permanent {
	if p, announced := announcedPermanentTarget(gs, item); announced {
		return p
	}
	if pick == nil {
		return nil
	}
	return pick()
}

func announcedPermStillOnBattlefield(gs *gameengine.GameState, p *gameengine.Permanent) bool {
	if gs == nil || p == nil {
		return false
	}
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, q := range s.Battlefield {
			if q == p {
				// A phased-out permanent is treated as though it doesn't
				// exist (CR 702.26b): an illegal target.
				return !p.PhasedOut
			}
		}
	}
	return false
}

// announcedAnyTarget reports whether item announced any target at all.
func announcedAnyTarget(item *gameengine.StackItem) bool {
	return item != nil && len(item.Targets) > 0
}

// announcedStackTarget returns item's first announced spell target still
// on the stack (nil if it has left it).
func announcedStackTarget(gs *gameengine.GameState, item *gameengine.StackItem) (*gameengine.StackItem, bool) {
	if item == nil {
		return nil, false
	}
	for _, t := range item.Targets {
		if t.Kind != gameengine.TargetKindStackItem || t.Stack == nil {
			continue
		}
		for _, si := range gs.Stack {
			if si == t.Stack {
				return si, true
			}
		}
		return nil, true
	}
	return nil, false
}

// announcedSeatTarget returns item's first announced player target.
func announcedSeatTarget(item *gameengine.StackItem) (int, bool) {
	if item == nil {
		return -1, false
	}
	for _, t := range item.Targets {
		if t.Kind == gameengine.TargetKindSeat {
			return t.Seat, true
		}
	}
	return -1, false
}
