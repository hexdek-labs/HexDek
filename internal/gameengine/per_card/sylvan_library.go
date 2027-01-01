package per_card

import (
	"slices"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func registerSylvanLibrary(r *Registry) {
	r.OnTrigger("Sylvan Library", "draw_step_controller", sylvanLibraryDraw)
}

// sylvanCardKeepScore returns a rough "should we keep this card" score.
// Higher = better to keep. Lands score low (tuckable for next-turn draws),
// 1-CMC cantrips score low, threats and answers score high.
func sylvanCardKeepScore(c *gameengine.Card) int {
	if c == nil {
		return -1
	}
	if cardHasType(c, "land") {
		return 0
	}
	cmc := cardCMC(c)
	if cmc <= 1 {
		return 1 // cantrips and 1-drops — easy to tuck and re-draw
	}
	if cmc >= 4 {
		return 4 // bombs / engine pieces — definitely keep
	}
	return 2 + cmc/2
}

func sylvanLibraryDraw(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "sylvan_library_draw"
	if gs == nil || perm == nil {
		return
	}
	// Only fires during controller's draw step.
	activeSeat, _ := ctx["active_seat"].(int)
	if activeSeat != perm.Controller {
		return
	}
	seat := perm.Controller
	if seat < 0 || seat >= len(gs.Seats) {
		return
	}
	s := gs.Seats[seat]

	if !gameengine.OfferOptionalAction(gs, seat, gameengine.OptionalActionOffer{Source: perm.Card.DisplayName(), Kind: "draw"}) {
		return
	}

	// Replacement effects can leave fewer than two cards eligible, even
	// when their controller elected to draw both additional cards.
	drawn := gameengine.DrawN(gs, seat, 2, perm)
	eligible := gs.CardsDrawnIntoHandThisTurn(seat)
	if len(eligible) == 0 {
		emit(gs, slug, "Sylvan Library", map[string]interface{}{"seat": seat, "drawn": drawn})
		return
	}

	var choices []gameengine.SylvanLibraryChoice
	if chooser, ok := s.Hat.(gameengine.SylvanLibraryChooser); ok {
		choices = chooser.ChooseSylvanLibraryCards(gs, seat, slices.Clone(eligible))
	}
	if !validSylvanChoices(eligible, choices) {
		choices = defaultSylvanChoices(s.Life, eligible)
	}

	var returned []*gameengine.Card
	returnedNames := []string{}
	decisions := []string{}
	lifePaid := 0
	for _, choice := range choices {
		name := choice.Card.DisplayName()
		if choice.PayLife && s.Life >= 4 && s.Flags["life_cant_change"] == 0 {
			gameengine.LoseLife(gs, seat, 4, "Sylvan Library")
			lifePaid += 4
			decisions = append(decisions, name+": keep ("+choice.Reason+")")
			continue
		}
		if choice.PayLife {
			choice.Reason = "cannot_pay_life"
		}
		returned = append(returned, choice.Card)
		returnedNames = append(returnedNames, name)
		decisions = append(decisions, name+": return ("+choice.Reason+")")
	}
	for i := len(returned) - 1; i >= 0; i-- {
		gameengine.MoveCard(gs, returned[i], seat, "hand", "library_top", "tuck-top")
	}
	if observer, ok := s.Hat.(interface {
		RememberSylvanLibraryReturns(*gameengine.GameState, int, []*gameengine.Card)
	}); ok {
		observer.RememberSylvanLibraryReturns(gs, seat, returned)
	}
	emit(gs, slug, "Sylvan Library", map[string]interface{}{
		"seat":           seat,
		"drawn":          drawn,
		"eligible":       len(eligible),
		"kept":           len(eligible) - len(returned),
		"returned":       len(returned),
		"returned_cards": returnedNames,
		"life_paid":      lifePaid,
		"life_now":       s.Life,
		"decisions":      decisions,
	})
	_ = gs.CheckEnd()
}

func validSylvanChoices(eligible []*gameengine.Card, choices []gameengine.SylvanLibraryChoice) bool {
	if len(choices) != min(2, len(eligible)) {
		return false
	}
	for _, choice := range choices {
		if !slices.Contains(eligible, choice.Card) {
			return false
		}
	}
	return len(choices) < 2 || choices[0].Card != choices[1].Card
}

func defaultSylvanChoices(life int, eligible []*gameengine.Card) []gameengine.SylvanLibraryChoice {
	slices.SortStableFunc(eligible, func(a, b *gameengine.Card) int {
		return sylvanCardKeepScore(b) - sylvanCardKeepScore(a)
	})
	// Keep the highest-ranked cards outside the choice, at no life cost.
	selected := eligible[max(0, len(eligible)-2):]
	choices := make([]gameengine.SylvanLibraryChoice, 0, len(selected))
	for _, card := range selected {
		pay := sylvanCardKeepScore(card) >= 2
		reason := "default_card_value"
		if pay && life-4 < 7 {
			pay, reason = false, "life_floor"
		}
		if pay {
			life -= 4
		}
		choices = append(choices, gameengine.SylvanLibraryChoice{Card: card, PayLife: pay, Reason: reason})
	}
	return choices
}
