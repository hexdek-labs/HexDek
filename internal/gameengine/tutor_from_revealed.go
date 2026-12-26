package gameengine

import (
	"github.com/hexdek/hexdek/internal/gameast"
)

// tutor_from_revealed.go — "Look at the top four cards of your library.
// Put one of them into your hand and the rest into your graveyard"
// (Forbidden Alchemy) and the ~100 other "put one/N of them ... and the
// rest on the bottom / into your graveyard" spells (Sleight of Hand,
// Worldly Counsel, Strategic Planning, Commune with Evil, ...).
//
// The export writes the second sentence as a Tutor whose query base is
// card_from_revealed and whose `rest` field says where the others go.
// Nothing read either: the generic tutor matched no card against that
// base, so nothing went to hand and nothing was milled. The pick now comes
// from the top N cards the preceding look/reveal saw (gs.lastRevealTop,
// set by resolveLookAt / resolveReveal), and the rest go where `rest` says
// ("graveyard", "bottom"; anything else stays on top).

// resolveTutorFromRevealed handles a card_from_revealed Tutor. Returns
// false when there is no preceding look/reveal to pick from.
func resolveTutorFromRevealed(gs *GameState, seat int, e *gameast.Tutor) bool {
	if gs == nil || e == nil || normalizeBase(e.Query.Base) != "card_from_revealed" || gs.lastRevealTop <= 0 {
		return false
	}
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	lib := gs.Seats[seat].Library
	n := gs.lastRevealTop
	gs.lastRevealTop = 0
	if n > len(lib) {
		n = len(lib)
	}
	top := append([]*Card(nil), lib[:n]...)
	count := 1
	if c, ok := evalNumber(gs, nil, &e.Count); ok && c > 0 {
		count = c
	}
	if count > len(top) {
		count = len(top)
	}
	matches := make([]match, 0, len(top))
	for i, c := range top {
		if c != nil {
			matches = append(matches, match{idx: i, card: c})
		}
	}
	picked := selectTutorMatches(gs, seat, matches, count, e, -1)
	taken := map[*Card]bool{}
	dest := e.Destination
	if dest == "" {
		dest = "hand"
	}
	for _, m := range picked {
		taken[m.card] = true
		if dest == "hand" {
			MoveCard(gs, m.card, seat, "library", "hand", "look_pick")
			continue
		}
		removeFromZone(gs.Seats[seat], m.card, ZoneLibrary)
		placeTutoredCard(gs, seat, m.card, dest)
	}
	var rest []*Card
	for _, c := range top {
		if c != nil && !taken[c] {
			rest = append(rest, c)
		}
	}
	switch e.Rest {
	case "graveyard":
		for _, c := range rest {
			MoveCard(gs, c, seat, "library", "graveyard", "look_rest_graveyard")
		}
	case "bottom":
		s := gs.Seats[seat]
		for _, c := range rest {
			removeFromZone(s, c, ZoneLibrary)
		}
		s.Library = append(s.Library, rest...)
	}
	gs.LogEvent(Event{
		Kind:   "tutor_from_revealed",
		Seat:   seat,
		Amount: len(picked),
		Details: map[string]interface{}{
			"looked": n,
			"rest":   e.Rest,
		},
	})
	return true
}
