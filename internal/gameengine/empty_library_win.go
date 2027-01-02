package gameengine

import "strings"

// empty_library_win.go — does emptying its own library win for this seat?
//
// Tainted Pact and Demonic Consultation can exile a player's whole library.
// That wins with Thassa's Oracle ("then if your library has X or fewer
// cards in it, you win the game") or Laboratory Maniac / Jace, Wielder of
// Mysteries ("if you would draw a card while your library has no cards in
// it, you win the game instead"), and loses on the next draw otherwise.
// Their handlers always took the combo line, and the AI decked itself
// (MAS full games, self_kill: 22 of 26 from Tainted Pact).

// EmptyLibraryWinAvailable reports whether seat can win with an empty
// library: it controls a permanent that wins when it would draw from an
// empty library, or, in its own main phase, it has a card in hand that wins
// when its library is small enough (with an empty library, any X) and the
// mana, colours included, to cast it now.
func EmptyLibraryWinAvailable(gs *GameState, seatIdx int) bool {
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil {
		return false
	}
	seat := gs.Seats[seatIdx]
	for _, p := range seat.Battlefield {
		if p != nil && p.Card != nil && !gs.HasLostAllAbilities(p) && drawFromEmptyLibraryWins(OracleTextLower(p.Card)) {
			return true
		}
	}
	// A card to cast: only in our own main phase (Thassa's Oracle is a
	// creature; cast in another player's turn it would wait past our draw
	// step and the empty library would lose first), with the colours paid.
	if gs.Active != seatIdx || gs.Phase != "main" {
		return false
	}
	est := AvailableResponseManaEstimate(gs, seat)
	for _, c := range seat.Hand {
		if c != nil && smallLibraryWins(OracleTextLower(c)) && CanPayCounterResponse(est, c, CalculateTotalCost(gs, c, seatIdx), false) {
			return true
		}
	}
	return false
}

func drawFromEmptyLibraryWins(text string) bool {
	return strings.Contains(text, "would draw a card while your library has no cards in it") && strings.Contains(text, "win the game")
}

// smallLibraryWins: "if X is greater than or equal to the number of cards
// in your library, you win the game" (Thassa's Oracle), or the printed
// "if your library has X or fewer cards in it, you win the game".
func smallLibraryWins(text string) bool {
	return strings.Contains(text, "number of cards in your library, you win the game") ||
		strings.Contains(text, "cards in it, you win the game")
}
