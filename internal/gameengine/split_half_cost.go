package gameengine

import (
	"strings"
	"sync"
)

// split_half_cost.go — tape r15 g1404 (Life // Death).
//
// A split card is cast as one of its halves and only that half's mana cost
// is paid (CR 709.3). The engine had no half choice, so a split card with a
// per_card handler that resolves one half was charged its combined cost:
// Life // Death's {1}{B} Death half cost {G}{1}{B} (three lands). A split
// card whose handler picks its half registers a policy here; the cast
// paths apply it so the card's cost while it is being cast is the chosen
// half's, and the handler resolves the half recorded on the card.

var (
	splitHalfMu       sync.RWMutex
	splitHalfPolicies = map[string]func(gs *GameState, seat int, card *Card) int{}
)

// RegisterSplitHalfPolicy registers the half chooser (0 = left half,
// 1 = right half) for the split card named name.
func RegisterSplitHalfPolicy(name string, choose func(gs *GameState, seat int, card *Card) int) {
	splitHalfMu.Lock()
	defer splitHalfMu.Unlock()
	splitHalfPolicies[name] = choose
}

// ApplySplitHalfCost sets card's mana cost and mana value to those of the
// half its policy would cast now, recording the half in card.SplitHalf
// (1 = left, 2 = right). No-op for cards without a policy.
func ApplySplitHalfCost(gs *GameState, seat int, card *Card) {
	if card == nil {
		return
	}
	splitHalfMu.RLock()
	choose := splitHalfPolicies[card.DisplayName()]
	splitHalfMu.RUnlock()
	if choose == nil {
		return
	}
	full := card.SplitFullCost
	if full == "" {
		full = card.ManaCostString
	}
	halves := strings.Split(full, " // ")
	if len(halves) != 2 {
		return
	}
	if card.SplitFullCost == "" {
		card.SplitFullCost, card.SplitFullCMC = full, card.CMC
	}
	h := choose(gs, seat, card)
	if h != 1 {
		h = 0
	}
	card.ManaCostString = strings.TrimSpace(halves[h])
	card.CMC = splitHalfManaValue(card.ManaCostString)
	card.SplitHalf = h + 1
}

// RestoreSplitHalfCost puts back a split card's combined cost (CR 709.4:
// off the stack it has both halves' characteristics).
func RestoreSplitHalfCost(card *Card) {
	if card == nil || card.SplitFullCost == "" {
		return
	}
	card.ManaCostString, card.CMC = card.SplitFullCost, card.SplitFullCMC
	card.SplitFullCost, card.SplitFullCMC, card.SplitHalf = "", 0, 0
}

func splitHalfManaValue(cost string) int {
	req := ParseCostRequirements(cost)
	n := req.Generic + len(req.Hybrid)
	for _, v := range req.Pure {
		n += v
	}
	return n
}
