package outcome

import (
	"regexp"
	"strconv"
	"strings"
)

// paid_optional_cost_r179.go — model the COST half of
// "you may <cost>. if you do, <payoff>".
//
// The parser emits that shape as
//
//	Optional_{ Body: Conditional{
//	    Condition: paid_optional_cost["discard a card"],
//	    Body:      Draw{1},
//	}}
//
// so the cost is a STRING inside the condition's args, not an Effect
// node. expand() walks Effect nodes, so the taken branch modelled only
// the payoff (Draw: hand +1, lib -1) and never the discard.
//
// That was harmless while the engine never paid the cost. r178 wired
// payOptionalCost (only `forage`, 2 of 717 nodes, had been handled), so
// the engine now correctly discards and THEN draws — and five cards in
// the CI sample started failing the OUTCOME gate with an actual diff
// that is correct Magic and an expectation that is not:
//
//	Academy Raider   "you may discard a card. if you do, draw a card"
//	  expected  hand +1, lib -1          (the draw alone)
//	  actual    hand 0, lib -1, gy +1    (discard THEN draw) <- correct
//
// The engine was right and the oracle was wrong. This closes that gap by
// composing the cost's delta into the taken branch.
//
// Deliberately narrow: only cost texts whose board effect is unambiguous
// are modelled. Anything else returns handled=false and the arm falls
// back to the payoff-only expectation, which is the pre-existing
// behaviour — a wrong expectation is bad, but inventing a cost delta for
// a cost we cannot read would be worse, because it would make the gate
// confidently wrong instead of visibly incomplete.

var (
	reCostDiscard  = regexp.MustCompile(`^discard (a|an|one|two|three|\d+) cards?$`)
	// "you may DRAW a card. if you do, discard a card" — Abomination of
	// Gudul, Academy Wall. The cost is itself a draw, which is why this
	// shape needs modelling too: without it the expectation carries the
	// discard alone.
	reCostDraw     = regexp.MustCompile(`^draw (a|an|one|two|three|\d+) cards?$`)
	reCostPayLife  = regexp.MustCompile(`^pay (\d+) life$`)
	reCostSacSelf  = regexp.MustCompile(`^sacrifice (this|~|it)\b`)
	reCostMana     = regexp.MustCompile(`^pay \{`)
	costWordToInt  = map[string]int{"a": 1, "an": 1, "one": 1, "two": 2, "three": 3}
)

// applyOptionalCostDelta folds the board effect of an optional cost into
// every delta in ds, for the controller's seat (0 in the harness board).
//
// Returns false when the cost text is not one it can model, leaving the
// caller to keep the payoff-only expectation.
func applyOptionalCostDelta(ds []*Delta, costText string) bool {
	cost := strings.ToLower(strings.TrimSpace(costText))
	if cost == "" {
		return false
	}
	switch {
	case reCostDiscard.MatchString(cost):
		m := reCostDiscard.FindStringSubmatch(cost)
		n, ok := costCount(m[1])
		if !ok {
			return false
		}
		// Discard moves cards hand -> graveyard.
		for _, d := range ds {
			d.HandBySeat[0] -= n
			d.GraveyardBySeat[0] += n
		}
		return true

	case reCostDraw.MatchString(cost):
		m := reCostDraw.FindStringSubmatch(cost)
		n, ok := costCount(m[1])
		if !ok {
			return false
		}
		// Draw moves cards library -> hand.
		for _, d := range ds {
			d.HandBySeat[0] += n
			d.LibraryBySeat[0] -= n
		}
		return true

	case reCostPayLife.MatchString(cost):
		m := reCostPayLife.FindStringSubmatch(cost)
		n, err := strconv.Atoi(m[1])
		if err != nil || n <= 0 {
			return false
		}
		for _, d := range ds {
			d.LifeBySeat[0] -= n
		}
		return true
	}

	// Mana costs move no tracked zone and the harness board does not
	// model a pool delta for them, so "pay {2}" is a no-op on the delta
	// rather than unmodellable — report handled with no change.
	if reCostMana.MatchString(cost) {
		return true
	}

	// Sacrifice-self and everything else (sacrifice a creature, exile a
	// card from your graveyard, tap an untapped creature, ...) touch the
	// battlefield or a zone whose identity matters, and the harness
	// board's contents decide the delta. Not modelled.
	_ = reCostSacSelf
	return false
}

func costCount(s string) (int, bool) {
	if n, ok := costWordToInt[s]; ok {
		return n, true
	}
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 {
		return 0, false
	}
	return n, true
}
