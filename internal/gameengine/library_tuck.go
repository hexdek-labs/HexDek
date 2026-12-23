package gameengine

import "strings"

// library_tuck.go — "put target card from [your | a | an opponent's]
// graveyard on the bottom of [your | its owner's] library" (Tomb Trawler,
// Chrome Companion, Barkform Harvester, Hoverstone Pilgrim, Epitaph Golem
// … 32,391 live parser-gap observations).
//
// The parser emits Modification{library_tuck, ["graveyard"]}; it had no
// resolve case, so the activation paid its cost and moved nothing. The
// scope is read from the ability text the card carries. The greedy target
// is the highest-mana-value card in scope — for an opposing graveyard that
// is graveyard hate (the best recursion target), for your own it stashes
// your best card where a later draw can find it.

func resolveLibraryTuck(gs *GameState, src *Permanent) bool {
	if gs == nil || src == nil || src.Card == nil {
		return false
	}
	seat := controllerSeat(src)
	text := OracleTextLower(src.Card)
	var seats []int
	switch {
	case strings.Contains(text, "from your graveyard on the bottom"):
		seats = []int{seat}
	case strings.Contains(text, "from an opponent's graveyard"):
		seats = gs.Opponents(seat)
	case strings.Contains(text, "from a graveyard"):
		seats = gs.Opponents(seat)
		seats = append(seats, seat)
	default:
		return false
	}
	var best *Card
	bestSeat := -1
	for _, s := range seats {
		if s < 0 || s >= len(gs.Seats) || gs.Seats[s] == nil {
			continue
		}
		for _, c := range gs.Seats[s].Graveyard {
			if c == nil {
				continue
			}
			if best == nil || ManaCostOf(c) > ManaCostOf(best) {
				best, bestSeat = c, s
			}
		}
	}
	if best == nil {
		return true // no legal target: nothing to do (not a gap)
	}
	MoveCard(gs, best, bestSeat, "graveyard", "library_bottom", "library_tuck")
	gs.LogEvent(Event{
		Kind:   "library_tuck",
		Seat:   seat,
		Source: sourceName(src),
		Details: map[string]interface{}{
			"card":       best.DisplayName(),
			"owner_seat": bestSeat,
		},
	})
	return true
}
