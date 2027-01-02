package per_card

import (
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerTaintedPact wires up Tainted Pact.
//
// Oracle text:
//
//	Exile the top card of your library. You may put that card into your
//	hand unless it has the same name as another card exiled this way.
//	Repeat this process until you put a card into your hand or you exile
//	two cards with the same name, whichever comes first.
//
// With a singleton deck no two names match, so the only stop is taking a
// card. The combo line takes none and empties the library, which wins
// only when an empty library wins (gameengine.EmptyLibraryWinAvailable:
// Thassa's Oracle to cast, Laboratory Maniac in play); otherwise the
// caster takes the first nonland card (any card once few are left), as a
// tutor, instead of decking itself. A Hat that implements
// TutorTargetChooser may decline the card.
func registerTaintedPact(r *Registry) {
	r.OnResolve("Tainted Pact", taintedPactResolve)
}

func taintedPactResolve(gs *gameengine.GameState, item *gameengine.StackItem) {
	const slug = "tainted_pact"
	if gs == nil || item == nil {
		return
	}
	seat := item.Controller
	if seat < 0 || seat >= len(gs.Seats) {
		return
	}
	s := gs.Seats[seat]
	comboLine := gameengine.EmptyLibraryWinAvailable(gs, seat)
	seen := map[string]bool{}
	exiled := 0
	duplicateHit := false
	var taken string
	for len(s.Library) > 0 {
		c := s.Library[0]
		if !comboLine && !seen[c.DisplayName()] && (!gameengine.CardHasTypeInZone(c, "library", "land") || len(s.Library) <= 5) &&
			taintedPactChooserTakes(gs, seat, c) {
			// Exiled, then put into hand from exile.
			gameengine.MoveCard(gs, c, seat, "library", "exile", "exile-from-library")
			exiled++
			gameengine.MoveCard(gs, c, seat, "exile", "hand", "tainted-pact-take")
			taken = c.DisplayName()
			break
		}
		if seen[c.DisplayName()] {
			// Exile the duplicate and STOP.
			gameengine.MoveCard(gs, c, seat, "library", "exile", "exile-from-library")
			exiled++
			duplicateHit = true
			break
		}
		seen[c.DisplayName()] = true
		gameengine.MoveCard(gs, c, seat, "library", "exile", "exile-from-library")
		exiled++
	}
	emit(gs, slug, "Tainted Pact", map[string]interface{}{
		"seat":              seat,
		"exiled":            exiled,
		"duplicate_hit":     duplicateHit,
		"taken":             taken,
		"combo_line":        comboLine,
		"library_remaining": len(s.Library),
	})
}

// taintedPactChooserTakes lets the seat's Hat veto taking c ("never take
// the card"): a TutorTargetChooser that returns no card declines.
func taintedPactChooserTakes(gs *gameengine.GameState, seat int, c *gameengine.Card) bool {
	tc, ok := gs.Seats[seat].Hat.(gameengine.TutorTargetChooser)
	if !ok || tc == nil {
		return true
	}
	picked := tc.ChooseTutorTargets(gs, seat, []*gameengine.Card{c}, 1, gameast.Filter{Base: "card", Quantifier: "one"}, "hand")
	return len(picked) == 1 && picked[0] == c
}
