package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// tempting_offer_accept.go — the opponents' "may" in a Tempting offer
// (CR 207.2c ability word; keywords_tempting_offer.go).
//
// With no decision layer every opponent declined, so Tempt with Discovery,
// Bunnies and Immortality never gave anyone but the caster anything, and
// the caster never got the extra copies the offer is built around.
//
// Policy (each opponent decides for itself, in APNAP order): accept when
// the base effect gives that player something it can use — a land it can
// find, a card to draw, a token, a creature card to return — and decline
// an offer that would hand the caster extra hasty attackers (Tempt with
// Vengeance's Elementals), the one offer where taking your copy mainly
// feeds the caster's attack. An effect the policy doesn't understand is
// declined (the old behaviour).

// DefaultTemptingOfferAccept returns the per-seat accept decision for base.
func DefaultTemptingOfferAccept(gs *GameState, base gameast.Effect) TemptingOfferAccept {
	return func(seat int) bool {
		if gs == nil || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil || gs.Seats[seat].Lost {
			return false
		}
		return !temptingOfferArmsCaster(base) && temptingOfferUseful(gs, gs.Seats[seat], base)
	}
}

// temptingOfferArmsCaster: the base makes hasty creature tokens.
func temptingOfferArmsCaster(eff gameast.Effect) bool {
	switch e := eff.(type) {
	case *gameast.Sequence:
		for _, it := range e.Items {
			if temptingOfferArmsCaster(it) {
				return true
			}
		}
	case *gameast.CreateToken:
		for _, k := range e.Keywords {
			if strings.EqualFold(k, "haste") {
				return true
			}
		}
	}
	return false
}

// temptingOfferUseful: the base does something for seat.
func temptingOfferUseful(gs *GameState, seat *Seat, eff gameast.Effect) bool {
	switch e := eff.(type) {
	case *gameast.Sequence:
		for _, it := range e.Items {
			if temptingOfferUseful(gs, seat, it) {
				return true
			}
		}
		return false
	case *gameast.Draw:
		return len(seat.Library) > 0
	case *gameast.CreateToken:
		return e.IsCopyOf == nil
	case *gameast.Tutor:
		base := strings.ToLower(e.Query.Base)
		for _, c := range seat.Library {
			if c == nil {
				continue
			}
			if !strings.Contains(base, "land") || cardHasTypeWord(c, "land") {
				return true
			}
		}
		return false
	case *gameast.Reanimate:
		want := strings.ToLower(e.Query.Base)
		for _, c := range seat.Graveyard {
			if c != nil && (want == "" || cardHasTypeWord(c, singularize(want))) {
				return true
			}
		}
		return false
	}
	return false
}
