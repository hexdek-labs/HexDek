package gameengine

// winnowing.go — "For each player, you choose a creature that player
// controls. Then each player sacrifices all other creatures they control
// that don't share a creature type with the chosen creature they control."
// (Winnowing).
//
// The export made it a for_each Conditional (condition_unrecognized, so
// nothing was chosen) followed by Sacrifice{base: other, all, actor:
// controller}, which made the CASTER sacrifice a creature and left every
// other player alone (tape r12 g1104 #1306). The spell body is now
// resolved as printed: the caster picks, for its own creatures, the one
// that keeps the most of them, and for each opponent the one that keeps
// the fewest; then every player sacrifices the rest.

func sharesCreatureType(gs *GameState, a, b *Permanent) bool {
	if a == nil || b == nil || a.Card == nil || b.Card == nil {
		return false
	}
	if cardHasKeyword(a.Card, "changeling") || keywordActive(gs, a, "changeling") {
		// a is a changeling: shares a type with any creature that has one.
		return len(cardCreatureSubtypes(b.Card)) > 0 || cardHasKeyword(b.Card, "changeling")
	}
	cb := GetEffectiveCharacteristics(gs, b)
	for _, t := range cardCreatureSubtypes(a.Card) {
		if permHasCreatureType(b, cb, t) {
			return true
		}
	}
	return false
}

// winnowingKeeps counts seat's creatures that survive if chosen is chosen.
func winnowingKeeps(gs *GameState, seat int, chosen *Permanent) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p == nil || p.PhasedOut || !p.IsCreature() {
			continue
		}
		if p == chosen || sharesCreatureType(gs, chosen, p) {
			n++
		}
	}
	return n
}

func resolveWinnowing(gs *GameState, src *Permanent) {
	caster := controllerSeat(src)
	for seat, s := range gs.Seats {
		if s == nil || s.Lost || s.LeftGame {
			continue
		}
		var chosen *Permanent
		best := -1
		for _, p := range s.Battlefield {
			if p == nil || p.PhasedOut || !p.IsCreature() {
				continue
			}
			k := winnowingKeeps(gs, seat, p)
			if seat == caster {
				k = -k
			}
			// minimise for opponents, maximise (minimise -k) for the caster
			if chosen == nil || k < best {
				chosen, best = p, k
			}
		}
		if chosen == nil {
			continue
		}
		var victims []*Permanent
		for _, p := range s.Battlefield {
			if p == nil || p.PhasedOut || !p.IsCreature() || p == chosen || sharesCreatureType(gs, chosen, p) {
				continue
			}
			victims = append(victims, p)
		}
		for _, v := range victims {
			SacrificePermanent(gs, v, "winnowing")
		}
		gs.LogEvent(Event{
			Kind:    "winnowing",
			Seat:    seat,
			Source:  sourceName(src),
			Amount:  len(victims),
			Details: map[string]interface{}{"chosen": chosen.Card.DisplayName()},
		})
	}
}
