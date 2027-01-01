package gameengine

import (
	"sort"
	"strings"
)

// amount_choice.go — the "how many / how much" player decision: "pay any
// amount of life", "sacrifice any number of creatures", "discard any
// number of cards". The player picks a number between Min and Max (the
// legal minimum of "any number" is zero); what the number buys follows
// ("then draw that many cards", "you gain 3 life for each creature
// sacrificed this way"), read from the resolution's effect chain.
//
// Before this the engine either refused these clauses (the residual text
// dispatcher left "sacrifice any number of X" unresolved rather than invent
// a count), read them as "all", or hard-coded a number ("pay any amount of
// life" paid 1, or half the life total).
//
// AmountChooser is an optional interface beside Hat; a player without it
// gets DefaultAmount.

// AmountRequest describes one "how many / how much" decision.
type AmountRequest struct {
	// Card is the card whose ability asks (may be nil).
	Card *Card
	// Kind is what is counted: "pay_life", "sacrifice", "discard".
	Kind string
	// Min and Max bound the number.
	Min, Max int
	// Useful is the most that still does anything (Plunge into Darkness
	// looks at that many cards: past a handful, more is waste). 0 = Max.
	Useful int
	// Need is how many units the spell needs before its controller can
	// afford it (a "costs {2} less for each" additional cost). 0 = none.
	Need int
	// Per names what each unit buys: "draw", "life", "damage", "mana",
	// "counters", "replace" (a land for a land), or "" when unknown.
	Per string
	// Permanents are the sacrifice candidates, in the order they would be
	// given up (least valuable first).
	Permanents []*Permanent
	// Cards are the discard candidates, least valuable first.
	Cards []*Card
}

// AmountChooser is the optional player decision for an AmountRequest.
type AmountChooser interface {
	ChooseAmount(gs *GameState, seatIdx int, req AmountRequest) int
}

// chooseAmount asks seatIdx's player and clamps the answer to
// [req.Min, req.Max]; a player without AmountChooser gets DefaultAmount.
func chooseAmount(gs *GameState, seatIdx int, req AmountRequest) int {
	if req.Max < req.Min {
		req.Max = req.Min
	}
	n := -1
	if gs != nil && seatIdx >= 0 && seatIdx < len(gs.Seats) && gs.Seats[seatIdx] != nil {
		if ac, ok := gs.Seats[seatIdx].Hat.(AmountChooser); ok && gs.Seats[seatIdx].Hat != nil {
			n = ac.ChooseAmount(gs, seatIdx, req)
		}
	}
	if n < 0 {
		n = DefaultAmount(gs, seatIdx, req)
	}
	if n < req.Min {
		n = req.Min
	}
	if n > req.Max {
		n = req.Max
	}
	gs.LogEvent(Event{
		Kind:   "amount_chosen",
		Seat:   seatIdx,
		Source: cardName(req.Card),
		Amount: n,
		Details: map[string]interface{}{
			"kind": req.Kind, "min": req.Min, "max": req.Max, "per": req.Per,
		},
	})
	return n
}

// DefaultAmount is the shared simple policy:
//   - pay life: up to Useful, keeping at least half the life total (and
//     never under 8);
//   - sacrifice: the tokens among the candidates, or every candidate when
//     each is replaced by another ("replace": Scapeshift's lands);
//   - a cost reducer ("mana"): what the spell needs to be affordable, plus
//     the tokens / graveyard cards that cost nothing to give up;
//   - discard: for a rummage ("draw"), the land cards beyond the first
//     while four or more lands are in play; otherwise none.
func DefaultAmount(gs *GameState, seatIdx int, req AmountRequest) int {
	n := req.Min
	switch req.Kind {
	case "pay_life":
		life := 0
		if gs != nil && seatIdx >= 0 && seatIdx < len(gs.Seats) && gs.Seats[seatIdx] != nil {
			life = gs.Seats[seatIdx].Life
		}
		keep := life / 2
		if keep < 8 {
			keep = 8
		}
		n = life - keep
		if req.Useful > 0 && n > req.Useful {
			n = req.Useful
		}
	case "sacrifice", "exile", "exile_graveyard":
		if req.Per == "mana" {
			// A cost reducer: what the spell needs to be affordable, plus
			// whatever is free to give up (tokens; graveyard cards).
			free := 0
			for _, p := range req.Permanents {
				if p != nil && p.IsToken() {
					free++
				}
			}
			if req.Kind == "exile_graveyard" {
				free = len(req.Cards)
			}
			n = req.Need
			if free > n {
				n = free
			}
			break
		}
		if req.Kind != "sacrifice" {
			n = 0
			break
		}
		if req.Per == "replace" {
			n = len(req.Permanents)
			break
		}
		n = 0
		for _, p := range req.Permanents {
			if p != nil && p.IsToken() {
				n++
			}
		}
	case "discard":
		if req.Per != "draw" || gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil {
			break
		}
		lands := 0
		for _, p := range gs.Seats[seatIdx].Battlefield {
			if p != nil && p.IsLand() {
				lands++
			}
		}
		if lands < 4 {
			break
		}
		inHand := 0
		for _, c := range req.Cards {
			if c != nil && cardHasType(c, "land") {
				inHand++
			}
		}
		if inHand > 1 {
			n = inHand - 1
		}
	}
	if n < req.Min {
		n = req.Min
	}
	if n > req.Max {
		n = req.Max
	}
	return n
}

// sortSacrificeCandidates orders permanents least valuable first: tokens,
// then lower mana value, then lower power.
func sortSacrificeCandidates(gs *GameState, ps []*Permanent) {
	sort.SliceStable(ps, func(i, j int) bool {
		ti, tj := ps[i].IsToken(), ps[j].IsToken()
		if ti != tj {
			return ti
		}
		mi, mj := ManaCostOf(ps[i].Card), ManaCostOf(ps[j].Card)
		if mi != mj {
			return mi < mj
		}
		return gs.PowerOf(ps[i]) < gs.PowerOf(ps[j])
	})
}

// sortDiscardCandidates orders cards least valuable first: lands, then
// lower mana value.
func sortDiscardCandidates(cs []*Card) {
	sort.SliceStable(cs, func(i, j int) bool {
		li, lj := cardHasType(cs[i], "land"), cardHasType(cs[j], "land")
		if li != lj {
			return li
		}
		return ManaCostOf(cs[i]) < ManaCostOf(cs[j])
	})
}

func cardName(c *Card) string {
	if c == nil {
		return ""
	}
	return c.DisplayName()
}

// payAnyAmountOfLife resolves "pay any amount of life": the controller
// chooses the amount (at most their life total, CR 119.4 — a simulation
// never pays itself to 0), pays it, and the resolution records it for a
// following "that many" (Plunge into Darkness, Necrodominance, Vizkopa
// Confessor). Returns the life paid.
func payAnyAmountOfLife(gs *GameState, src *Permanent) int {
	seat := controllerSeat(src)
	if gs == nil || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return 0
	}
	life := gs.Seats[seat].Life
	if life <= 1 || (gs.Seats[seat].Flags != nil && gs.Seats[seat].Flags["life_cant_change"] > 0) {
		chainSetChosenAmount(gs, 0)
		return 0
	}
	var card *Card
	if src != nil {
		card = src.Card
	}
	n := chooseAmount(gs, seat, AmountRequest{Card: card, Kind: "pay_life", Min: 0, Max: life - 1, Useful: payLifeUseful(card)})
	if n > 0 {
		LoseLife(gs, seat, n, sourceName(src))
		gs.Seats[seat].Turn.LifePaid += n
	}
	chainSetChosenAmount(gs, n)
	return n
}

// payLifeUseful is how much life is worth paying for what the card does
// with the amount: a handful of cards looked at or drawn.
func payLifeUseful(card *Card) int {
	if card == nil {
		return 0
	}
	text := OracleTextLower(card)
	switch {
	case strings.Contains(text, "look at that many") || strings.Contains(text, "reveals that many"):
		return 5
	case strings.Contains(text, "draw that many"):
		return 4
	}
	return 0
}
