package per_card

import (
	"sort"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerLordWindgrace wires Lord Windgrace.
//
// Oracle text (prod ast_dataset.jsonl):
//
//	+2: Discard a card, then draw a card. If a land card is discarded
//	    this way, draw an additional card.
//	−3: Return up to two target land cards from your graveyard to the
//	    battlefield.
//	−11: Destroy up to six target nonland permanents, then create six
//	     2/2 green Cat Warrior creature tokens with forestwalk.
//	Lord Windgrace can be your commander.
//
// The handler used to implement different text (+2 returned a discarded
// land, −11 destroyed every nonland permanent and fetched every land), took
// its ability number as the position among activated abilities while the
// dispatcher passes the AST index (so −3 ran the −11), moved loyalty a
// second time after the engine paid it, and let the parsed effect run as
// well. It now does each printed ability once and owns it (AST abilities
// 0, 2 and 3; 1 is the +2's "if a land card ..." sentence).
func registerLordWindgrace(r *Registry) {
	r.OnETB("Lord Windgrace", lordWindgraceETB)
	r.OnActivated("Lord Windgrace", lordWindgraceActivate)
	r.OwnsActivatedEffect("Lord Windgrace", 0, 2, 3)
}

func lordWindgraceETB(gs *gameengine.GameState, perm *gameengine.Permanent) {
	if gs == nil || perm == nil {
		return
	}
	if perm.Counters == nil {
		perm.Counters = map[string]int{}
	}
	if perm.Counters["loyalty"] == 0 {
		perm.Counters["loyalty"] = 5
	}
}

func lordWindgraceActivate(gs *gameengine.GameState, src *gameengine.Permanent, abilityIdx int, ctx map[string]interface{}) {
	if gs == nil || src == nil || src.Card == nil {
		return
	}
	paid := activationCostsPaid(ctx)
	switch activatedOrdinal(src, abilityIdx) {
	case 0:
		addLoyaltyUnlessPaid(src, 2, paid)
		lordWindgracePlusTwo(gs, src)
	case 1:
		addLoyaltyUnlessPaid(src, -3, paid)
		lordWindgraceMinusThree(gs, src)
	case 2:
		addLoyaltyUnlessPaid(src, -11, paid)
		lordWindgraceMinusEleven(gs, src)
	}
}

// +2: Discard a card, then draw a card. If a land card is discarded this
// way, draw an additional card.
func lordWindgracePlusTwo(gs *gameengine.GameState, src *gameengine.Permanent) {
	const slug = "lord_windgrace_plus_two_loot"
	seat := src.Controller
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return
	}
	s := gs.Seats[seat]
	discarded, wasLand := "", false
	if len(s.Hand) > 0 {
		pick := lordWindgracePickDiscard(s.Hand)
		discarded, wasLand = pick.DisplayName(), cardHasType(pick, "land")
		gameengine.DiscardCard(gs, pick, seat)
	}
	drew := 0
	if drawOne(gs, seat, src.Card.DisplayName()) != nil {
		drew++
	}
	if wasLand && drawOne(gs, seat, src.Card.DisplayName()) != nil {
		drew++
	}
	emit(gs, slug, src.Card.DisplayName(), map[string]interface{}{
		"seat":      seat,
		"loyalty":   src.Counters["loyalty"],
		"discarded": discarded,
		"land":      wasLand,
		"drew":      drew,
	})
}

func lordWindgraceMinusThree(gs *gameengine.GameState, src *gameengine.Permanent) {
	const slug = "lord_windgrace_minus_three_recur_lands"
	seat := src.Controller
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return
	}
	s := gs.Seats[seat]
	picks := lordWindgracePickGraveyardLands(s.Graveyard, 2)
	if len(picks) == 0 {
		emitFail(gs, slug, src.Card.DisplayName(), "no_lands_in_graveyard", map[string]interface{}{
			"seat":    seat,
			"loyalty": src.Counters["loyalty"],
		})
		return
	}
	returnedNames := make([]string, 0, len(picks))
	for _, c := range picks {
		gameengine.MoveCard(gs, c, seat, "graveyard", "battlefield", "lord_windgrace_minus_three")
		returnedNames = append(returnedNames, c.DisplayName())
	}
	emit(gs, slug, src.Card.DisplayName(), map[string]interface{}{
		"seat":     seat,
		"loyalty":  src.Counters["loyalty"],
		"returned": returnedNames,
	})
}

// −11: Destroy up to six target nonland permanents, then create six 2/2
// green Cat Warrior creature tokens with forestwalk. The targets are the
// opponents' six most expensive nonland permanents.
func lordWindgraceMinusEleven(gs *gameengine.GameState, src *gameengine.Permanent) {
	const slug = "lord_windgrace_minus_eleven"
	seat := src.Controller
	var targets []*gameengine.Permanent
	for i, sp := range gs.Seats {
		if sp == nil || i == seat {
			continue
		}
		for _, p := range sp.Battlefield {
			if p == nil || p.Card == nil || p.IsLand() || p.PhasedOut {
				continue
			}
			targets = append(targets, p)
		}
	}
	sort.SliceStable(targets, func(a, b int) bool { return cardCMC(targets[a].Card) > cardCMC(targets[b].Card) })
	if len(targets) > 6 {
		targets = targets[:6]
	}
	destroyed := 0
	for _, p := range targets {
		if gameengine.DestroyPermanent(gs, p, src) {
			destroyed++
		}
	}
	for i := 0; i < 6; i++ {
		tok := gameengine.CreateCreatureToken(gs, seat, "Cat Warrior", []string{"creature", "cat", "warrior"}, 2, 2)
		if tok != nil {
			if tok.Card != nil {
				tok.Card.Colors = []string{"G"}
			}
			gameengine.SetKeywordFlags(gs, tok, "forestwalk")
		}
	}
	emit(gs, slug, src.Card.DisplayName(), map[string]interface{}{
		"seat":      seat,
		"loyalty":   src.Counters["loyalty"],
		"destroyed": destroyed,
		"tokens":    6,
	})
	_ = gs.CheckEnd()
}

// lordWindgracePickDiscard returns the card to discard for the +2 ability:
// a land if there is one (it draws an extra card), otherwise the cheapest
// card.
func lordWindgracePickDiscard(hand []*gameengine.Card) *gameengine.Card {
	for _, c := range hand {
		if c != nil && cardHasType(c, "land") {
			return c
		}
	}
	var best *gameengine.Card
	bestCMC := 1<<31 - 1
	for _, c := range hand {
		if c == nil {
			continue
		}
		cmc := cardCMC(c)
		if cmc < bestCMC {
			bestCMC = cmc
			best = c
		}
	}
	if best == nil && len(hand) > 0 {
		return hand[0]
	}
	return best
}

// lordWindgracePickGraveyardLands returns up to n land cards from the
// graveyard, preferring non-basic lands (higher value targets like
// duals/fetches). Stops at n picks.
func lordWindgracePickGraveyardLands(graveyard []*gameengine.Card, n int) []*gameengine.Card {
	if n <= 0 {
		return nil
	}
	out := make([]*gameengine.Card, 0, n)
	// Pass 1: non-basic lands.
	for _, c := range graveyard {
		if c == nil || !cardHasType(c, "land") {
			continue
		}
		if cardHasType(c, "basic") {
			continue
		}
		out = append(out, c)
		if len(out) >= n {
			return out
		}
	}
	// Pass 2: any remaining land (basics + anything missed).
	if len(out) < n {
		for _, c := range graveyard {
			if c == nil || !cardHasType(c, "land") {
				continue
			}
			if containsCardPtr(out, c) {
				continue
			}
			out = append(out, c)
			if len(out) >= n {
				return out
			}
		}
	}
	return out
}

func cardInZone(zone []*gameengine.Card, want *gameengine.Card) bool {
	for _, c := range zone {
		if c == want {
			return true
		}
	}
	return false
}

func containsCardPtr(slice []*gameengine.Card, want *gameengine.Card) bool {
	for _, c := range slice {
		if c == want {
			return true
		}
	}
	return false
}
