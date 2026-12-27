package gameengine

// each_opponent_choices.go — "each foe" halves of friend-or-foe spells
// where each opponent chooses among its own creatures (astload
// placeholder_sentences.go placeholderFoeEffects).
//
//	Regna's Sanction      "Each foe chooses one untapped creature they
//	                       control, then taps the rest."
//	Zndrsplt's Judgment   "Each foe returns a creature they control to its
//	                       owner's hand."
//
// Each opponent chooses for itself: it keeps its strongest untapped
// creature untapped, and returns its least valuable creature (lowest mana
// value, then lowest power). Bounded: one pass over each opponent's
// battlefield, no triggers re-fire from here.

// resolveEachOpponentTapsAllButOne taps every untapped creature each
// opponent controls except the one it keeps.
func resolveEachOpponentTapsAllButOne(gs *GameState, src *Permanent) {
	if gs == nil {
		return
	}
	for _, opp := range gs.LivingOpponents(controllerSeat(src)) {
		var keep *Permanent
		var untapped []*Permanent
		for _, p := range gs.Seats[opp].Battlefield {
			if p == nil || p.Tapped || p.PhasedOut || !p.IsCreature() {
				continue
			}
			untapped = append(untapped, p)
			if keep == nil || gs.PowerOf(p)+gs.ToughnessOf(p) > gs.PowerOf(keep)+gs.ToughnessOf(keep) {
				keep = p
			}
		}
		for _, p := range untapped {
			if p != keep {
				p.Tapped = true
			}
		}
		gs.LogEvent(Event{Kind: "tap_all_but_one", Seat: opp, Source: sourceName(src), Amount: len(untapped) - 1})
	}
}

// plainCopyBase: a copy filter base the permanent matcher reads exactly
// (the token-copy fallback scan honours it; resolveCreateTokenCopy).
func plainCopyBase(base string) bool {
	switch base {
	case "creature", "artifact", "enchantment", "land", "permanent", "planeswalker":
		return true
	}
	return false
}

// resolveEachOpponentReturnsOwnCreature: each opponent returns one creature
// it controls to its owner's hand.
func resolveEachOpponentReturnsOwnCreature(gs *GameState, src *Permanent) {
	if gs == nil {
		return
	}
	for _, opp := range gs.LivingOpponents(controllerSeat(src)) {
		var pick *Permanent
		for _, p := range gs.Seats[opp].Battlefield {
			if p == nil || p.PhasedOut || !p.IsCreature() || p.Card == nil {
				continue
			}
			if pick == nil || p.Card.CMC < pick.Card.CMC ||
				(p.Card.CMC == pick.Card.CMC && gs.PowerOf(p) < gs.PowerOf(pick)) {
				pick = p
			}
		}
		if pick != nil {
			BouncePermanent(gs, pick, src, "hand")
		}
	}
}
