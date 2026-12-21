package gameengine

// Bloodchief Ascension has two intervening-if triggers. Their eligibility
// must be checked when the event happens, not when an unconditional legacy
// per-card callback resolves. Use the existing deferred trigger queue.
func bloodchiefThreshold(gs *GameState, controller int) bool {
	for _, seat := range gs.Opponents(controller) {
		if gs.Seats[seat].Turn.LifeLost >= 2 {
			return true
		}
	}
	return false
}

func observeBloodchiefEndStep(gs *GameState) {
	for _, p := range payoffSources(gs, "Bloodchief Ascension") {
		controller := p.Controller
		if !bloodchiefThreshold(gs, controller) {
			continue
		}
		queuePayoff(gs, p, func(g *GameState) {
			// Check the same turn's life-loss condition again. A counter
			// cannot be placed on an object that has left the battlefield.
			if bloodchiefThreshold(g, controller) && permanentOnBattlefield(g, p) && !p.PhasedOut {
				PutCountersTriggered(g, p, "quest", 1, p)
			}
		})
	}
}

// Only an actual card arrival counts: tokens are not cards, redirected
// destinations are not graveyard entries, and the graveyard belongs to the
// card's owner, not necessarily the controller of a stolen permanent.
// Observe the canonical zone-change trigger once rather than both legacy
// zone_change notifications emitted by the non-battlefield mover.
func observeBloodchiefGraveyard(gs *GameState, perm *Permanent, card *Card, fromZone, toZone string) {
	if card == nil || toZone != "graveyard" || fromZone == "graveyard" || (perm != nil && perm.IsToken()) || CardHasTypeExact(card, "token") {
		return
	}
	sources := payoffSources(gs, "Bloodchief Ascension")
	if len(sources) == 0 {
		return
	}
	// Use the actual destination, including legacy fixture cards with a
	// zero-value Owner field. Do not mistake a redirected card for an entry.
	owner := -1
	for i, seat := range gs.Seats {
		if seat == nil || seat.Lost || seat.LeftGame {
			continue
		}
		for _, c := range seat.Graveyard {
			if c == card {
				owner = i
				break
			}
		}
		if owner >= 0 {
			break
		}
	}
	if owner < 0 {
		return
	}
	for _, p := range sources {
		controller := p.Controller
		if owner == controller || p.Counters["quest"] < 3 {
			continue
		}
		queuePayoff(gs, p, func(g *GameState) {
			// The trigger keeps its original controller. Its intervening-if
			// uses the source's current or last-known counters at resolution.
			// AI policy opts into the optional drain, as before.
			if p.Counters["quest"] < 3 || SeatHasLeftGame(g, owner) || g.Seats[owner].Lost {
				return
			}
			LoseLife(g, owner, 2, "Bloodchief Ascension")
			GainLife(g, controller, 2, "Bloodchief Ascension")
		})
	}
}
