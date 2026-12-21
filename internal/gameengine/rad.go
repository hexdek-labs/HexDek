package gameengine

// Rad counter trigger — Fallout set mechanic (24 cards).
//
// CR (Radiation token): "At the beginning of your precombat main phase,
// if you have any rad counters, mill that many cards. For each nonland
// card milled this way, you lose 1 life and a rad counter."
// Rad counters are removed per NONLAND card milled, not per total milled.

// FireRadCounterTriggers processes rad counters only for the active player. Called
// at the beginning of the precombat main phase (wired from
// tournament/turn.go). If the active player has rad counters > 0:
//  1. Mills rad_count cards, subject to mill replacements and library size
//  2. Loses 1 life per nonland card milled
//  3. Removes rad counters equal to the number of nonland cards milled
func FireRadCounterTriggers(gs *GameState) {
	if gs == nil {
		return
	}
	// Finish the radiation instruction (including life loss) before mill triggers.
	defer EndTriggerBatch(gs, BeginTriggerBatch(gs))
	for i, s := range gs.Seats {
		if i != gs.Active || s == nil || s.Lost || s.LeftGame {
			continue
		}
		radCount := 0
		if s.Flags != nil {
			radCount = s.Flags["rad_counters"]
		}
		if radCount <= 0 {
			continue
		}

		// Apply count replacements to the entire mill instruction. Radiation
		// loses life for each nonland actually milled, including extra cards.
		milled := MillCards(gs, i, radCount, nil, "mill")
		cardsMilled := len(milled)
		nonlandMilled := 0
		for _, card := range milled {
			if !CardHasTypeExact(card, "land") {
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
		if s.Flags != nil {
			s.Flags["rad_counters"] -= nonlandMilled
			if s.Flags["rad_counters"] < 0 {
				s.Flags["rad_counters"] = 0
			}
		}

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
}
