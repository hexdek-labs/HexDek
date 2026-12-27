package gameengine

import (
	"strings"
	"sync"

	"github.com/hexdek/hexdek/internal/gameast"
)

// split_half_cost.go — split cards (CR 709).
//
// CR 709.3: a player chooses which half of a split card they are casting
// before putting it onto the stack, and only that half is evaluated and
// put onto the stack; CR 709.3b: on the stack only the half being cast
// exists. CR 709.4: in every other zone the card has both halves'
// characteristics combined.
//
// The AST export writes one merged ability list and the combined cost
// ("{1}{R} // {1}{U}"), so every split card resolved BOTH halves for the
// combined cost (tape r15 g1404: Life // Death charged {G}{1}{B}). The card
// builder now splits a split card's AST into its halves (Card.Faces,
// FaceLayout "split"); the cast paths put the chosen half on the card as
// it is cast (cost, mana value, type line, colours, abilities) and
// MoveCard takes it off when the card leaves the stack.
//
// Fuse (CR 702.102) is the one way to cast both halves together: a fused
// split card keeps its merged abilities and combined cost.
//
// A split card whose per_card handler picks its own half at resolution
// registers a policy instead (Life // Death, whose AST is a placeholder).

var (
	splitHalfMu       sync.RWMutex
	splitHalfPolicies = map[string]func(gs *GameState, seat int, card *Card) int{}
)

// SplitHalfFused is Card.SplitHalf for a fused split card.
const SplitHalfFused = 3

// RegisterSplitHalfPolicy registers the half chooser (0 = left half,
// 1 = right half) for the split card named name.
func RegisterSplitHalfPolicy(name string, choose func(gs *GameState, seat int, card *Card) int) {
	splitHalfMu.Lock()
	defer splitHalfMu.Unlock()
	splitHalfPolicies[name] = choose
}

func splitHalfPolicy(card *Card) func(gs *GameState, seat int, card *Card) int {
	splitHalfMu.RLock()
	defer splitHalfMu.RUnlock()
	return splitHalfPolicies[card.DisplayName()]
}

// IsSplitCard: a split card whose halves the card builder separated.
func IsSplitCard(c *Card) bool {
	return c != nil && c.FaceLayout == "split" && len(c.Faces) == 2 &&
		c.Faces[0].AST != nil && c.Faces[1].AST != nil
}

// IsFuseSplitCard: a split card with fuse (both halves may be cast
// together from a hand).
func IsFuseSplitCard(c *Card) bool {
	if !IsSplitCard(c) {
		return false
	}
	ast := c.AST
	if c.splitSaved != nil {
		ast = c.splitSaved.ast
	}
	if ast == nil {
		return false
	}
	for _, ab := range ast.Abilities {
		if k, ok := ab.(*gameast.Keyword); ok && strings.EqualFold(k.Name, "fuse") {
			return true
		}
	}
	return false
}

// splitSave holds a split card's combined characteristics while one half
// is on it.
type splitSave struct {
	cost     string
	cmc      int
	ast      *gameast.CardAST
	types    []string
	typeLine string
	colors   []string
}

func (c *Card) saveSplit() {
	if c.splitSaved != nil {
		return
	}
	c.splitSaved = &splitSave{cost: c.ManaCostString, cmc: c.CMC, ast: c.AST,
		types: c.Types, typeLine: c.TypeLine, colors: c.Colors}
	c.SplitFullCost, c.SplitFullCMC = c.ManaCostString, c.CMC
}

// UseSplitHalf puts half h (0 = left, 1 = right, SplitHalfFused = both) of
// split card c on it, from its combined characteristics.
func UseSplitHalf(c *Card, h int) {
	if !IsSplitCard(c) {
		return
	}
	RestoreSplitHalfCost(c)
	c.saveSplit()
	if h == SplitHalfFused {
		c.SplitHalf = SplitHalfFused
		return
	}
	if h != 1 {
		h = 0
	}
	f := c.Faces[h]
	c.ManaCostString = f.ManaCost
	c.CMC = splitHalfManaValue(f.ManaCost)
	c.AST = f.AST
	if len(f.Types) > 0 {
		c.Types = append([]string(nil), f.Types...)
	}
	if f.TypeLine != "" {
		c.TypeLine = f.TypeLine
	}
	if len(f.Colors) > 0 {
		c.Colors = append([]string(nil), f.Colors...)
	} else {
		// oracle-cards omits a split half's colours: they are its cost's.
		c.Colors = nil
		req := ParseCostRequirements(f.ManaCost)
		for slot, col := range []string{"W", "U", "B", "R", "G"} {
			if req.Pure[slot] > 0 {
				c.Colors = append(c.Colors, col)
			}
		}
	}
	c.landProfileReady, c.ProducedColorsReady, c.oracleTextAST = false, false, nil
	c.SplitHalf = h + 1
}

// ApplySplitHalfCost puts on card the half it is about to be cast as:
// a half the cast request already chose (Card.SplitHalf), else its
// per_card policy's, else the half the seat can best cast now.
func ApplySplitHalfCost(gs *GameState, seat int, card *Card) {
	if card == nil {
		return
	}
	if choose := splitHalfPolicy(card); choose != nil {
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
		return
	}
	if !IsSplitCard(card) || card.splitSaved != nil && card.SplitHalf != 0 {
		return // not a split card, or the half is already chosen
	}
	UseSplitHalf(card, ChooseSplitHalf(gs, seat, card))
}

// ChooseSplitHalf picks the half the seat can cast now: fused when the
// card has fuse and both halves are affordable together, else the
// affordable half with the higher mana value (the left half on a tie or
// when neither is affordable).
func ChooseSplitHalf(gs *GameState, seat int, card *Card) int {
	if !IsSplitCard(card) || gs == nil || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return 0
	}
	affordable := func(h int) bool { return SplitHalfAffordable(gs, seat, card, h) }
	if IsFuseSplitCard(card) && affordable(SplitHalfFused) {
		return SplitHalfFused
	}
	l, r := affordable(0), affordable(1)
	switch {
	case l && r:
		if splitHalfManaValue(card.Faces[1].ManaCost) > splitHalfManaValue(card.Faces[0].ManaCost) {
			return 1
		}
		return 0
	case r:
		return 1
	}
	return 0
}

// splitFaceHasKeyword: half h of split card c has keyword kw.
func splitFaceHasKeyword(c *Card, h int, kw string) bool {
	if !IsSplitCard(c) || h < 0 || h > 1 {
		return false
	}
	for _, ab := range c.Faces[h].AST.Abilities {
		if k, ok := ab.(*gameast.Keyword); ok && strings.EqualFold(k.Name, kw) {
			return true
		}
	}
	return false
}

// SplitAftermathHalf is the half of split card c with aftermath, or -1.
func SplitAftermathHalf(c *Card) int {
	for h := 0; h < 2; h++ {
		if splitFaceHasKeyword(c, h, "aftermath") {
			return h
		}
	}
	return -1
}

// SplitHalfAffordable: the seat's untapped sources and pool can pay half h
// (SplitHalfFused = both halves) of split card card, cost modifiers and
// coloured pips included.
func SplitHalfAffordable(gs *GameState, seat int, card *Card, h int) bool {
	if !IsSplitCard(card) || gs == nil || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	// An aftermath half is cast only from a graveyard (CR 702.127a).
	if h != SplitHalfFused && splitFaceHasKeyword(card, h, "aftermath") {
		return false
	}
	{
		probe := *card
		probe.splitSaved = nil
		if card.splitSaved != nil {
			s := card.splitSaved
			probe.ManaCostString, probe.CMC, probe.AST = s.cost, s.cmc, s.ast
			probe.Types, probe.TypeLine, probe.Colors = s.types, s.typeLine, s.colors
		}
		probe.SplitHalf = 0
		UseSplitHalf(&probe, h)
		cost := CalculateTotalCost(gs, &probe, seat)
		est := AvailableColoredManaEstimate(gs, gs.Seats[seat])
		return est.Total() >= cost && canPayColoredCost(est, &probe, cost)
	}
}

// RestoreSplitHalfCost puts back a split card's combined characteristics
// (CR 709.4: off the stack it has both halves').
func RestoreSplitHalfCost(card *Card) {
	if card == nil {
		return
	}
	if s := card.splitSaved; s != nil {
		card.ManaCostString, card.CMC, card.AST = s.cost, s.cmc, s.ast
		card.Types, card.TypeLine, card.Colors = s.types, s.typeLine, s.colors
		card.landProfileReady, card.ProducedColorsReady, card.oracleTextAST = false, false, nil
		card.splitSaved = nil
		card.SplitFullCost, card.SplitFullCMC, card.SplitHalf = "", 0, 0
		return
	}
	if card.SplitFullCost == "" {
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
