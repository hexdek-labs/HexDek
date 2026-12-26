package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// residual_sacrifice_lands_search.go — Scapeshift: "Sacrifice any number
// of lands. Search your library for up to that many land cards, put them
// onto the battlefield tapped, then shuffle."
//
// Both sentences exported as parsed_effect_residual text nothing matched,
// so Scapeshift resolved doing nothing (tape r11 g1003 #407, g1004 #478).
//
// "Sacrifice any number of lands": the caster sacrifices as many lands as
// it can replace from its library (no more, so it never loses lands),
// tapped ones first, and the count is recorded for the next sentence.
// "Search your library for up to that many land cards, put them onto the
// battlefield tapped, then shuffle" fetches that many through the generic
// tutor (filter, Opposition Agent, shuffle).

const (
	sacrificeAnyNumberOfLandsText = "sacrifice any number of lands"
	searchThatManyLandsTappedText = "search your library for up to that many land cards, put them onto the battlefield tapped, then shuffle"
)

func resolveSacrificeLandsSearchResidual(gs *GameState, src *Permanent, raw string) bool {
	if gs == nil || src == nil {
		return false
	}
	low := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), ".")
	seat := controllerSeat(src)
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	switch low {
	case sacrificeAnyNumberOfLandsText:
		inLibrary := 0
		for _, c := range gs.Seats[seat].Library {
			if c != nil && cardHasType(c, "land") {
				inLibrary++
			}
		}
		var tapped, untapped []*Permanent
		for _, p := range gs.Seats[seat].Battlefield {
			if p == nil || p.PhasedOut || !p.IsLand() {
				continue
			}
			if p.Tapped {
				tapped = append(tapped, p)
			} else {
				untapped = append(untapped, p)
			}
		}
		lands := append(tapped, untapped...)
		n := len(lands)
		if inLibrary < n {
			n = inLibrary
		}
		for _, p := range lands[:n] {
			SacrificePermanent(gs, p, "scapeshift")
		}
		chainSetAmount(gs, n)
		gs.LogEvent(Event{Kind: "sacrifice_lands", Seat: seat, Source: sourceName(src), Amount: n})
		return true
	case searchThatManyLandsTappedText:
		n := 0
		if ch := currentChain(gs); ch != nil && ch.hasLastAmount {
			n = ch.lastAmount
		}
		if n <= 0 {
			gs.LogEvent(Event{Kind: "search_lands", Seat: seat, Source: sourceName(src), Amount: 0})
			return true
		}
		ResolveTutorGeneric(gs, seat, &gameast.Tutor{
			Query:        gameast.Filter{Base: "land", Quantifier: "up_to_n", Count: gameast.NumInt(n)},
			Destination:  "battlefield_tapped",
			Count:        *gameast.NumInt(n),
			ShuffleAfter: true,
		})
		return true
	}
	return false
}
