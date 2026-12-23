package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// fractured_sanity.go — per_card handler for Fractured Sanity.
//
// Oracle text (Sorcery, {U}{U}{U}):
//
//	Each opponent mills fourteen cards.
//	Cycling {1}{U}
//	When you cycle this card, each opponent mills four cards.
//
// Why this needs a per_card handler: the spell body parsed to inert
// scaffold, so on resolution Fractured Sanity milled nobody — a marquee
// mill-deck finisher running dead. Verified inert: no registered handler
// for "Fractured Sanity".
//
// The spell mills each opponent in one instruction. The cycling ability
// runs through the separate cycling pipeline.

func init() {
	registerFracturedSanity(Global())
	AddResetHook(registerFracturedSanity)
}

func registerFracturedSanity(r *Registry) {
	if r == nil {
		return
	}
	r.OnResolve("Fractured Sanity", fracturedSanityResolve)
}

func fracturedSanityResolve(gs *gameengine.GameState, item *gameengine.StackItem) {
	const slug = "fractured_sanity"
	if gs == nil || item == nil {
		return
	}
	seat := item.Controller
	if seat < 0 || seat >= len(gs.Seats) {
		return
	}
	source := &gameengine.Permanent{Card: item.Card, Controller: seat}
	total := 0
	for _, result := range gameengine.MillBatch(gs, gs.Opponents(seat), 14, source) {
		total += len(result.Cards)
		for _, card := range result.Cards {
			gs.LogEvent(gameengine.Event{
				Kind:    "mill",
				Seat:    seat,
				Target:  result.Seat,
				Source:  slug,
				Amount:  1,
				Details: map[string]interface{}{"card": card.DisplayName()},
			})
		}
	}
	emit(gs, slug, "Fractured Sanity", map[string]interface{}{
		"seat":         seat,
		"total_milled": total,
	})
	_ = gs.CheckEnd()
}
