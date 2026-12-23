package gameengine

// CardsDrawnIntoHandThisTurn returns the cards in this hand that arrived
// there by being drawn during the current turn.
func (gs *GameState) CardsDrawnIntoHandThisTurn(seat int) []*Card {
	var drawn []*Card
	for _, card := range gs.Seats[seat].Hand {
		if card != nil && card.drawnIntoHandTurn == gs.Turn+1 {
			drawn = append(drawn, card)
		}
	}
	return drawn
}

// SylvanLibraryChoice is one of the eligible cards selected by the player.
// Unpaid cards appear in library order, first card on top.
type SylvanLibraryChoice struct {
	Card    *Card
	PayLife bool
	Reason  string
}

// SylvanLibraryChooser chooses exactly two eligible cards, or every eligible
// card if there are fewer. A nil choice delegates to the default policy.
type SylvanLibraryChooser interface {
	ChooseSylvanLibraryCards(gs *GameState, seat int, eligible []*Card) []SylvanLibraryChoice
}
