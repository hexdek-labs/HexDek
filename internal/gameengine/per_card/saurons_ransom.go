package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Sauron's Ransom — {1}{U}{B} Instant.
//
//	Choose an opponent. They look at the top four cards of your library
//	and separate them into a face-down pile and a face-up pile. Put one
//	pile into your hand and the other into your graveyard. The Ring
//	tempts you.
//
// The AST is a bare <per-card:saurons_ransom> placeholder and no handler
// was registered, so the spell did nothing: no cards moved and the Ring
// never tempted (tape r5 g403, r2 g101).
//
// Policy: the chosen opponent splits the four cards to leave you the
// weakest best pile (they try every split and take the one whose better
// pile is worth the least); you take the better pile. Which pile is face
// down only matters to a human, so it is not modelled.
func init() {
	registerSauronsRansom(Global())
	AddResetHook(registerSauronsRansom)
}

func registerSauronsRansom(r *Registry) {
	r.OnResolve("Sauron's Ransom", sauronsRansomResolve)
}

// sauronsRansomCardValue is a rough card worth for the pile split: a
// nonland is worth its mana value plus one, a land is worth one.
func sauronsRansomCardValue(c *gameengine.Card) int {
	if c == nil {
		return 0
	}
	if cardHasType(c, "land") {
		return 1
	}
	return cardCMC(c) + 1
}

func sauronsRansomResolve(gs *gameengine.GameState, item *gameengine.StackItem) {
	const slug = "saurons_ransom"
	if gs == nil || item == nil {
		return
	}
	seat := item.Controller
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return
	}
	s := gs.Seats[seat]

	// Choose an opponent: the first living one (the split policy below
	// is the same whoever splits).
	opp := -1
	for _, o := range gs.Opponents(seat) {
		if os := gs.Seats[o]; os != nil && !os.Lost {
			opp = o
			break
		}
	}

	n := 4
	if len(s.Library) < n {
		n = len(s.Library)
	}
	top := append([]*gameengine.Card(nil), s.Library[:n]...)

	// Opponent's split: minimise the value of the better pile.
	bestMask, bestMax := 0, -1
	for mask := 0; mask < 1<<n; mask++ {
		a, b := 0, 0
		for i := 0; i < n; i++ {
			if mask&(1<<i) != 0 {
				a += sauronsRansomCardValue(top[i])
			} else {
				b += sauronsRansomCardValue(top[i])
			}
		}
		hi := a
		if b > hi {
			hi = b
		}
		if bestMax < 0 || hi < bestMax {
			bestMask, bestMax = mask, hi
		}
	}
	var pileA, pileB []*gameengine.Card
	va, vb := 0, 0
	for i := 0; i < n; i++ {
		if bestMask&(1<<i) != 0 {
			pileA = append(pileA, top[i])
			va += sauronsRansomCardValue(top[i])
		} else {
			pileB = append(pileB, top[i])
			vb += sauronsRansomCardValue(top[i])
		}
	}
	// You take the better pile (ties: the bigger one).
	hand, gy := pileA, pileB
	if vb > va || (vb == va && len(pileB) > len(pileA)) {
		hand, gy = pileB, pileA
	}
	var toHand, toGy []string
	for _, c := range hand {
		gameengine.MoveCard(gs, c, seat, "library", "hand", slug)
		toHand = append(toHand, c.DisplayName())
	}
	for _, c := range gy {
		gameengine.MoveCard(gs, c, seat, "library", "graveyard", slug)
		toGy = append(toGy, c.DisplayName())
	}
	emit(gs, slug, "Sauron's Ransom", map[string]interface{}{
		"seat":      seat,
		"opponent":  opp,
		"to_hand":   toHand,
		"to_grave":  toGy,
		"looked_at": n,
	})

	gameengine.TheRingTemptsYou(gs, seat)
}
