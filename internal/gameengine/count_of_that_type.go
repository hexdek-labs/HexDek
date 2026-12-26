package gameengine

// count_of_that_type.go — "Choose a creature type. Draw a card for each
// permanent you control of that type." (Distant Melody; tape r15 #414: the
// draw_per filter "permanent you control of that type" was unrecognised,
// so the spell drew nothing with three Wraiths on the board.)
//
// "That type" is the creature type chosen as the effect resolves: the
// source's recorded choice when it has one (Permanent.ChosenCreatureType),
// otherwise the type that the most of the controller's permanents share
// (the choice the caster wants for "for each permanent of that type").

// chosenTypeForCount returns the creature type a "... of that type" count
// reads for src's controller seat.
func chosenTypeForCount(gs *GameState, src *Permanent, seat int) string {
	if src != nil && src.ChosenCreatureType != "" {
		return src.ChosenCreatureType
	}
	if gs == nil || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return ""
	}
	var order []string
	seen := map[string]bool{}
	for _, p := range gs.Seats[seat].Battlefield {
		if p == nil || p.Card == nil {
			continue
		}
		for _, st := range cardCreatureSubtypes(p.Card) {
			if !seen[st] {
				seen[st] = true
				order = append(order, st)
			}
		}
	}
	best, bestN := "", 0
	for _, t := range order {
		if n := countOfCreatureType(gs, seat, t); n > bestN {
			best, bestN = t, n
		}
	}
	if best != "" && src != nil {
		src.ChosenCreatureType = best
	}
	return best
}

// countOfCreatureType counts seat's permanents with creature type t
// (layer-aware, so changelings count).
func countOfCreatureType(gs *GameState, seat int, t string) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && permanentHasSubtypeNoun(gs, p, t) {
			n++
		}
	}
	return n
}
