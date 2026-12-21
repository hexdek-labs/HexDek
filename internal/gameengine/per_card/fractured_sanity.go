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
// Implemented here (OnResolve): each opponent mills 14, via the shared simultaneous MillBatch instruction. The cycling-trigger "mill 4" mode is a separate
// cast/cycle path, not the resolve body, and is left to the cycling
// pipeline.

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
	requests := []gameengine.MillRequest{}
	for _, opp := range gs.Opponents(seat) {
		requests = append(requests, gameengine.MillRequest{Seat: opp, Count: 14})
	}
	total := 0
	for _, result := range gameengine.MillBatch(gs, requests, item.Source, slug) {
		total += len(result.Cards)
		gs.LogEvent(gameengine.Event{Kind: "mill", Seat: seat, Target: result.Seat, Source: slug, Amount: len(result.Cards)})
	}
	emit(gs, slug, "Fractured Sanity", map[string]interface{}{
		"seat":         seat,
		"total_milled": total,
	})
	_ = gs.CheckEnd()
}
