package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/mana"
)

// r178 — paid_optional_cost payment.
//
// CR §601.2b "you may X. If you do, Y" parses to a Conditional gated on
// Condition{kind:"paid_optional_cost", args:["<cost text>"]}. Until r178
// exactly ONE cost kind was wired — forage — which the 2026-10-16 AST
// dataset shows is the single rarest arg on the list: 2 nodes of 717,
// across 705 cards. Every other optional cost returned handled=false,
// evalCondition failed closed on the unrecognized kind, and the gated
// body never ran. It is the largest unrecognized kind on the live box:
// paid_optional_cost:1,021,846 across 272,914 games, ~3.7 per game.
//
// The cost is paid from the FLOATING pool only, never by tapping
// sources. That is the engine's existing convention for an auxiliary
// mana payment outside the cast pipeline — payManaWard (stack.go) does
// exactly this, and it is why a "pay {1}" gate will often and correctly
// decline. Reaching into the battlefield mid-resolution to tap lands
// would be a new capability, not a bug fix, and the AI has no model of
// which sources it wanted to keep up.
//
// A cost shape this file does not understand still returns
// handled=false, so it keeps failing closed and keeps appearing in the
// census. That burn-down list is the instrument; silently answering
// "paid" for a cost we did not actually pay would destroy it.

var (
	rePayLife     = regexp.MustCompile(`^pay (\d+) life$`)
	rePayMana     = regexp.MustCompile(`^pay ((?:\{[^}]+\})+)$`)
	reDiscardN    = regexp.MustCompile(`^discard (a|an|one|two|three|four) cards?$`)
	reDrawN       = regexp.MustCompile(`^draw (a|an|one|two|three|four) cards?$`)
	reEnergyPip   = regexp.MustCompile(`\{e\}`)
	reHybridOrPhy = regexp.MustCompile(`\{[^}]*[/][^}]*\}`)
	// reTwoColorHybrid matches a two-colour hybrid pip such as {g/w}
	// (CR 107.4e): payable with either half. {2/w} and Phyrexian {w/p}
	// are left to reHybridOrPhy's fail-closed path.
	reTwoColorHybrid = regexp.MustCompile(`\{([wubrg])/([wubrg])\}`)
)

// payOptionalCost pays the named optional cost if it is one this engine
// knows how to pay. Contract matches resolvePaidOptionalCost:
//
//	handled=false → cost shape unknown; caller keeps the fail-closed path
//	handled=true, took=false → shape known, player could not or did not pay
//	handled=true, took=true  → cost paid, the "if you do" body should run
//
// Payment is atomic: a cost is fully checked before anything is spent, so
// a declined cost leaves no partial debit behind.
func payOptionalCost(gs *GameState, src *Permanent, name string) (handled, took bool) {
	if gs == nil || src == nil {
		return false, false
	}
	seatIdx := src.Controller
	if seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return false, false
	}
	seat := gs.Seats[seatIdx]
	if seat == nil {
		return false, false
	}
	cost := strings.ToLower(strings.TrimSpace(name))

	switch {
	case rePayMana.MatchString(cost):
		m := rePayMana.FindStringSubmatch(cost)
		return payOptionalManaCost(gs, src, seat, m[1])

	case rePayLife.MatchString(cost):
		m := rePayLife.FindStringSubmatch(cost)
		n, _ := strconv.Atoi(m[1])
		// CR §118.4 allows paying life down to 0, but an optional cost
		// that kills its own controller is never the right line for a
		// simulation, and the gated body cannot matter to a dead
		// player. Require strictly more life than the cost.
		if n <= 0 || seat.Life <= n {
			return true, false
		}
		LoseLife(gs, seatIdx, n, sourceName(src)+" (optional cost)")
		logOptionalCostPaid(gs, src, cost, n)
		return true, true

	case cost == "pay any amount of life":
		// Necrodominance: "you may pay any amount of life. If you do,
		// draw that many cards" — the amount is the player's choice
		// (amount_choice.go); paying 0 is not doing it.
		if n := payAnyAmountOfLife(gs, src); n > 0 {
			logOptionalCostPaid(gs, src, cost, n)
			return true, true
		}
		return true, false

	case cost == "discard your hand":
		if len(seat.Hand) == 0 {
			return true, false
		}
		paid := len(seat.Hand)
		for _, c := range append([]*Card(nil), seat.Hand...) {
			DiscardCard(gs, c, seatIdx)
		}
		logOptionalCostPaid(gs, src, cost, paid)
		return true, true

	case reDiscardN.MatchString(cost):
		m := reDiscardN.FindStringSubmatch(cost)
		n, ok := wordToInt(m[1])
		if !ok || n <= 0 {
			return false, false
		}
		if len(seat.Hand) < n {
			return true, false
		}
		picks := chooseCardsToDiscard(gs, seatIdx, seat, n)
		if len(picks) < n {
			return true, false
		}
		for _, c := range picks {
			DiscardCard(gs, c, seatIdx)
		}
		logOptionalCostPaid(gs, src, cost, n)
		return true, true

	case reDrawN.MatchString(cost):
		// "You may draw a card. If you do, discard a card." The parser
		// files the LOOT as the cost and the discard as the gated body,
		// so paying here means drawing — the same shape as forage,
		// where the upside landed in the cost slot.
		m := reDrawN.FindStringSubmatch(cost)
		n, ok := wordToInt(m[1])
		if !ok || n <= 0 {
			return false, false
		}
		if len(seat.Library) < n {
			return true, false
		}
		if DrawN(gs, seatIdx, n, src) < n {
			return true, false
		}
		logOptionalCostPaid(gs, src, cost, n)
		return true, true
	}

	return false, false
}

// payOptionalManaCost pays a printed mana cost from the floating pool.
// Energy pips are a separate resource (CR §106.11) and route to
// PayEnergy.
//
// Returns handled=false — NOT a declined payment — for a cost shape it
// refuses to guess at: hybrid and Phyrexian pips (which color does the
// AI want to spend?), {X} (no value is announced during resolution), and
// anything mana.Parse rejects. handled=false keeps the gate failing
// closed and keeps the shape on the census burn-down list; handled=true
// with took=false would quietly retire it as "known, just not paid".
func payOptionalManaCost(gs *GameState, src *Permanent, seat *Seat, costText string) (handled, took bool) {
	// CR 107.4e — a two-colour hybrid pip ({g/w}) is paid with either
	// half. Peel those off; every other hybrid or Phyrexian shape still
	// fails closed. Before this, Emiel the Blessed's "you may pay {G/W}"
	// and the six other hybrid optional costs in the corpus never paid.
	printed := costText
	var hybrids [][2]string
	for _, m := range reTwoColorHybrid.FindAllStringSubmatch(costText, -1) {
		hybrids = append(hybrids, [2]string{strings.ToUpper(m[1]), strings.ToUpper(m[2])})
	}
	rest := reTwoColorHybrid.ReplaceAllString(costText, "")
	if reHybridOrPhy.MatchString(rest) {
		return false, false
	}
	if len(hybrids) > 0 {
		costText = rest
	}
	// Energy is not mana. A cost is either all-energy or has none;
	// nothing in the corpus mixes them.
	if n := len(reEnergyPip.FindAllString(costText, -1)); n > 0 {
		if reEnergyPip.ReplaceAllString(costText, "") != "" {
			return false, false
		}
		if !PayEnergy(gs, seat.Idx, n) {
			return true, false
		}
		logOptionalCostPaid(gs, src, "pay "+costText, n)
		return true, true
	}
	c, err := mana.Parse(strings.ToUpper(costText))
	if err != nil {
		return false, false
	}
	if c.Variable > 0 {
		return false, false
	}

	// The player decides, and a yes taps mana sources as needed
	// (optional_cost_offer.go).
	offer := OptionalCostOffer{Source: sourceName(src), Cost: strings.ToUpper(printed), ManaValue: c.CMC() + len(hybrids)}
	if !chooseOptionalCost(gs, seat.Idx, offer) {
		logOptionalCostDeclined(gs, src, offer)
		return true, false
	}
	if seat.ManaPool < offer.ManaValue || (len(hybrids) == 0 && !CanSupplyColoredPipsForCost(EnsureTypedPool(seat), strings.ToUpper(costText))) {
		fundCost := strings.ToUpper(costText)
		FundManaForCost(gs, seat, fundCost, offer.ManaValue, nil)
	}

	p := EnsureTypedPool(seat)
	// Atomicity by snapshot-and-restore. Per-pip pre-checks are NOT
	// sufficient: for {1}{u} against a lone blue, CanPayColored("U",1)
	// and CanPayGeneric(1) each pass on their own — they both see the
	// same single blue — and the pips together need two mana. Paying
	// against a snapshot is the only check that composes.
	snapshot := *p
	snapshot.Restricted = append([]RestrictedMana(nil), p.Restricted...)
	legacy := seat.ManaPool
	rollback := func() (bool, bool) {
		*p = snapshot
		seat.ManaPool = legacy
		return true, false
	}

	// Colored pips first: they are the restrictive ones, and generic can
	// be covered by whatever is left.
	paidPips := 0
	for _, h := range hybrids {
		// Spend whichever half is more plentiful so a later pip of the
		// scarcer colour still finds mana.
		first, second := h[0], h[1]
		if hybridColorCount(p, second) > hybridColorCount(p, first) {
			first, second = second, first
		}
		if PayColoredPip(p, first, "") == "" && PayColoredPip(p, second, "") == "" {
			return rollback()
		}
		paidPips++
	}
	for color, n := range c.Colored {
		for i := 0; i < n; i++ {
			if PayColoredPip(p, string(color), "") == "" {
				return rollback()
			}
			paidPips++
		}
	}
	// Mirror the colored spend into the legacy scalar immediately.
	// SyncManaAfterSpend only drains the TYPED pool down to the scalar,
	// never the other way, so it cannot do this — and PayGenericCost
	// falls back to the scalar whenever the typed pool reads empty. For
	// {1}{u} against a lone blue that fallback paid the generic out of
	// the very mana the blue pip had just spent, and a cost that should
	// have been declined read as paid.
	if paidPips > 0 {
		if seat.ManaPool >= paidPips {
			seat.ManaPool -= paidPips
		} else {
			seat.ManaPool = 0
		}
	}
	if c.Generic > 0 && !PayGenericCost(gs, seat, c.Generic, "", "optional_cost", sourceName(src)) {
		return rollback()
	}
	SyncManaAfterSpend(seat)
	gs.Legality.NoteManaSpend(seat.Idx, c.CMC()+len(hybrids)) // aux payment, not a spell cost
	logOptionalCostPaid(gs, src, "pay "+printed, c.CMC()+len(hybrids))
	return true, true
}

// hybridColorCount reads one colour's floating amount from the typed pool.
func hybridColorCount(p *ColoredManaPool, color string) int {
	switch color {
	case "W":
		return p.W
	case "U":
		return p.U
	case "B":
		return p.B
	case "R":
		return p.R
	case "G":
		return p.G
	}
	return 0
}

// chooseCardsToDiscard asks the seat's hat which cards to pitch, falling
// back to the front of hand when the seat has none (test and replay
// paths). CR §701.8 — the player chooses.
func chooseCardsToDiscard(gs *GameState, seatIdx int, seat *Seat, n int) []*Card {
	if seat.Hat != nil {
		if picks := seat.Hat.ChooseDiscard(gs, seatIdx, seat.Hand, n); len(picks) >= n {
			return picks[:n]
		}
	}
	if len(seat.Hand) < n {
		return nil
	}
	return append([]*Card(nil), seat.Hand[:n]...)
}

func logOptionalCostPaid(gs *GameState, src *Permanent, cost string, amount int) {
	gs.LogEvent(Event{
		Kind:   "optional_cost_paid",
		Seat:   controllerSeat(src),
		Target: -1,
		Source: sourceName(src),
		Amount: amount,
		Details: map[string]interface{}{
			"cost": cost,
			"rule": "601.2b",
		},
	})
}

func logOptionalCostDeclined(gs *GameState, src *Permanent, offer OptionalCostOffer) {
	gs.LogEvent(Event{
		Kind: "optional_cost_declined", Seat: controllerSeat(src), Source: offer.Source, Amount: offer.ManaValue,
		Details: map[string]interface{}{"cost": offer.Cost},
	})
}
