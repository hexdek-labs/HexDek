package gameengine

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

	// Keep triggers from the mill pending until radiation has finished.
	defer EndTriggerBatch(gs, BeginTriggerBatch(gs))
	var milled []*Card
	if results := MillBatch(gs, []int{i}, radCount, nil); len(results) != 0 {
		milled = results[0].Cards
	}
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
	s.Flags["rad_counters"] = max(0, s.Flags["rad_counters"]-nonlandMilled)

	gs.LogEvent(Event{
		Kind:   "rad_trigger",
		Seat:   i,
		Amount: radCount,
		Details: map[string]interface{}{
			"cards_milled":   len(milled),
			"nonland_milled": nonlandMilled,
			"rad_remaining":  s.Flags["rad_counters"],
		},
	})
}
