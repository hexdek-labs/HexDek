package gameengine

// rebound.go — Rebound (rule 702.88). "If you cast this spell from your
// hand, exile it as it resolves. At the beginning of your next upkeep, you
// may cast this card from exile without paying its mana cost."
//
// The keyword had an empty section in keywords_batch5.go and nothing read
// it, so Ephemerate and friends went to the graveyard (tape r6 g506). The
// spell is exiled as it resolves and a one-shot delayed trigger at its
// controller's next upkeep casts it from exile for free (the AI always
// takes the "may").

// reboundApplies reports whether item is a rebound spell cast from hand.
func reboundApplies(item *StackItem) bool {
	if item == nil || item.Card == nil || item.IsCopy {
		return false
	}
	if item.CastZone != "" && item.CastZone != "hand" {
		return false
	}
	return CardHasKeyword(item.Card, "rebound")
}

// exileWithRebound moves the resolving rebound spell to its owner's exile
// and schedules the free recast at its controller's next upkeep.
func exileWithRebound(gs *GameState, item *StackItem) {
	card := item.Card
	owner := card.Owner
	if owner < 0 || owner >= len(gs.Seats) {
		owner = item.Controller
	}
	MoveCard(gs, card, owner, "stack", "exile", "rebound")
	seat := item.Controller
	gs.LogEvent(Event{
		Kind:   "resolve",
		Seat:   seat,
		Source: card.DisplayName(),
		Details: map[string]interface{}{
			"to":       "exile",
			"reason":   "rebound",
			"rule":     "702.88a",
			"stack_id": item.ID,
		},
	})
	gs.RegisterDelayedTrigger(&DelayedTrigger{
		TriggerAt:      "your_next_upkeep",
		ControllerSeat: seat,
		SourceCardName: card.DisplayName(),
		CreatedTurn:    gs.Turn,
		OneShot:        true,
		EffectFn: func(gs *GameState) {
			if owner < 0 || owner >= len(gs.Seats) || gs.Seats[owner] == nil {
				return
			}
			inExile := false
			for _, c := range gs.Seats[owner].Exile {
				if c == card {
					inExile = true
					break
				}
			}
			if !inExile || SeatHasLeftGame(gs, seat) {
				return
			}
			perm := NewFreeCastFromExilePermission(seat, "rebound")
			if _, err := CastFromZone(gs, seat, card, ZoneExile, perm, nil); err != nil {
				gs.LogEvent(Event{
					Kind:   "rebound_cast_declined",
					Seat:   seat,
					Source: card.DisplayName(),
					Details: map[string]interface{}{
						"reason": err.Error(),
						"rule":   "702.88a",
					},
				})
			}
		},
	})
}
