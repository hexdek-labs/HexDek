package gameengine

// land_entered_tally.go — TurnCounters.LandsEntered: lands that entered
// the battlefield under a seat's control this turn, played or put there
// (a fetched land counts). Smuggler's Share reads it ("each opponent who
// had two or more lands enter the battlefield under their control this
// turn"); LandsPlayed only counts land drops.
//
// Counted once per permanent at the ETB chokepoint: a permanent is a new
// object each time it enters, and the flag keeps a second pass over the
// same object (re-fired ETB processing) from counting it twice.

const flagLandEntryCounted = "_land_entry_counted"

func countLandEntered(gs *GameState, perm *Permanent) {
	if gs == nil || perm == nil || perm.Card == nil || !perm.IsLand() {
		return
	}
	if perm.Flags == nil {
		perm.Flags = map[string]int{}
	}
	if perm.Flags[flagLandEntryCounted] != 0 {
		return
	}
	perm.Flags[flagLandEntryCounted] = 1
	if perm.Controller >= 0 && perm.Controller < len(gs.Seats) && gs.Seats[perm.Controller] != nil {
		gs.Seats[perm.Controller].Turn.LandsEntered++
	}
}
