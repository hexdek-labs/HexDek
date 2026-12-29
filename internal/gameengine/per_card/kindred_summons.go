package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerKindredSummons wires Kindred Summons:
//
//	Choose a creature type. Reveal cards from the top of your library until
//	you reveal X creature cards of the chosen type, where X is the number of
//	creatures you control of that type. Put those cards onto the battlefield,
//	then shuffle the rest of the revealed cards into your library.
//
// Not shared: 8 cards look for a chosen type, each putting it somewhere
// else.
func registerKindredSummons(r *Registry) {
	r.OnResolve("Kindred Summons", func(gs *gameengine.GameState, it *gameengine.StackItem) {
		s := gs.Seats[it.Controller]
		t, x := mostCommonCreatureType(gs, it.Controller)
		var put []cardEntry
		for _, c := range s.Library {
			if len(put) == x {
				break
			}
			if cardHasType(c, "creature") && (cardHasType(c, t) || cardHasKeyword(c, "changeling")) {
				put = append(put, cardEntry{seat: it.Controller, card: c})
			}
		}
		enterBattlefieldTogether(gs, put, false)
		shuffleLibraryPerCard(gs, it.Controller)
	})
	castUseful("Kindred Summons", func(gs *gameengine.GameState, seat int, _ *gameengine.Card) bool {
		_, x := mostCommonCreatureType(gs, seat)
		return x >= 2
	})

}

// mostCommonCreatureType is the creature type seat controls most of, with the
// number of creatures of it.
func mostCommonCreatureType(gs *gameengine.GameState, seat int) (string, int) {
	best, most := "", 0
	seen := map[string]bool{}
	for _, p := range gs.Seats[seat].Battlefield {
		if p == nil || !p.IsCreature() {
			continue
		}
		for _, t := range p.Card.Types {
			if seen[t] || !gameengine.CardIsCreatureType(p.Card, t) || t == "creature" || t == "token" || t == "legendary" || t == "artifact" || t == "enchantment" || t == "land" {
				continue
			}
			seen[t] = true
			n := 0
			for _, q := range gs.Seats[seat].Battlefield {
				if q != nil && q.IsCreature() && !q.PhasedOut && hasCreatureType(gs, q, t) {
					n++
				}
			}
			if n > most {
				best, most = t, n
			}
		}
	}
	return best, most
}
