package gameengine

import "strings"

// Rad counter trigger — Fallout set mechanic (24 cards).
//
// CR (Radiation token): "At the beginning of your precombat main phase,
// if you have any rad counters, mill that many cards. For each nonland
// card milled this way, you lose 1 life and a rad counter."
// Rad counters are removed per NONLAND card milled, not per total milled.

// FireRadCounterTriggers processes the active player's rad counters at the
// beginning of their precombat main phase.
func FireRadCounterTriggers(gs *GameState) {
	if gs == nil || gs.Active < 0 || gs.Active >= len(gs.Seats) {
		return
	}
	i := gs.Active
	s := gs.Seats[i]
	if s == nil || s.Lost || s.LeftGame {
		return
	}
	radCount := s.Flags["rad_counters"]
	if radCount <= 0 {
		return
	}

	// Mill radCount cards (or whatever remains in library).
	nonlandMilled := 0
	cardsMilled := 0
	for j := 0; j < radCount && len(s.Library) > 0; j++ {
		card := s.Library[0]
		MoveCard(gs, card, i, "library", "graveyard", "mill")
		cardsMilled++
		isLand := false
		if card != nil {
			for _, t := range card.Types {
				if strings.ToLower(t) == "land" {
					isLand = true
					break
				}
			}
		}
		if !isLand {
			nonlandMilled++
		}
	}

	// Lose life for each nonland card milled.
	if nonlandMilled > 0 {
		LoseLife(gs, i, nonlandMilled, "rad_counters")
	}

	// Remove rad counters equal to the number of NONLAND cards milled.
	// CR: "For each nonland card milled this way, you lose 1 life
	// and a rad counter." — one rad counter removed per nonland, NOT
	// per total cards milled.
	s.Flags["rad_counters"] = max(0, s.Flags["rad_counters"]-nonlandMilled)

	gs.LogEvent(Event{
		Kind:   "rad_trigger",
		Seat:   i,
		Amount: radCount,
		Details: map[string]interface{}{
			"cards_milled":   cardsMilled,
			"nonland_milled": nonlandMilled,
			"rad_remaining":  s.Flags["rad_counters"],
		},
	})
}
