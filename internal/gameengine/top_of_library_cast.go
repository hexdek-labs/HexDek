package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// top_of_library_cast.go — "You may play lands and cast spells from the top
// of your library." (Bolas's Citadel, Future Sight, Magus of the Future,
// One with the Multiverse.) Citadel adds "If you cast a spell this way, pay
// life equal to its mana value rather than pay its mana cost."
//
// Bolas's Citadel granted a cast permission to whatever card was on top as
// it entered, and nothing granted the next top card, so after the first
// cast from the library the rest could not be cast (and the old grant stayed
// on a card that was no longer on top). The permission now follows the top
// card: asking for a library card's grant answers from the permanents its
// owner controls (only the top card is meant).

const topOfLibraryGrantSource = "top of library"

// topOfLibraryCastPermission is the permission seat has to cast the top
// card of its library, or nil. lifeCost reports Citadel's life payment.
func topOfLibraryCastPermission(gs *GameState, seat int) (ok, lifeCost bool) {
	if gs == nil || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false, false
	}
	for _, p := range gs.Seats[seat].Battlefield {
		if p == nil || p.Card == nil || p.Card.AST == nil || IsFaceDown(p) || gs.HasLostAllAbilities(p) {
			continue
		}
		perm, life := false, false
		for _, ab := range p.Card.AST.Abilities {
			st, isStatic := ab.(*gameast.Static)
			if !isStatic || st.Condition != nil {
				continue
			}
			raw := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(st.Raw)), ".")
			switch {
			case raw == "you may play lands and cast spells from the top of your library",
				raw == "you may cast spells from the top of your library":
				perm = true
			case strings.HasPrefix(raw, "if you cast a spell this way, pay life equal to its mana value rather than pay its mana cost"):
				life = true
			}
		}
		if perm {
			return true, life
		}
	}
	return false, false
}

// topOfLibraryGrant keeps card's top-of-library grant in step with where
// the card is: granted while it is the top card of its owner's library and
// a permission applies, removed otherwise.
func topOfLibraryGrant(gs *GameState, card *Card) {
	if gs == nil || card == nil || card.Owner < 0 || card.Owner >= len(gs.Seats) || gs.Seats[card.Owner] == nil {
		return
	}
	lib := gs.Seats[card.Owner].Library
	onTop := len(lib) > 0 && lib[0] == card
	existing := gs.ZoneCastGrants[card]
	ok, life := false, false
	if onTop && !cardHasType(card, "land") {
		ok, life = topOfLibraryCastPermission(gs, card.Owner)
	}
	if !ok {
		if existing != nil && existing.SourceName == topOfLibraryGrantSource {
			RemoveZoneCastGrant(gs, card)
		}
		return
	}
	if existing != nil {
		return
	}
	lifeCost := 0
	if life {
		lifeCost = manaCostOf(card)
		if lifeCost <= 0 {
			lifeCost = 0
		}
	}
	perm := NewLibraryCastPermission(lifeCost)
	if life && lifeCost == 0 {
		perm.ManaCost = 0 // pay life equal to a mana value of 0: free
	}
	perm.RequireController = card.Owner
	perm.SourceName = topOfLibraryGrantSource
	RegisterZoneCastGrant(gs, card, perm)
}
