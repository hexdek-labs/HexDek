package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// mill_cost.go — "Mill a card" / "Mill N cards" as an activation cost
// (Millikin and Deranged Assistant: "{T}, Mill a card: Add {C}."; Charmed
// Pendant, Rot Farm Skeleton, Sinister Concoction). The parser leaves it in
// Cost.Extra and ActivateAbility never paid it: tape r14 g1301 Millikin
// made mana every upkeep with S0's library unchanged. A cost has to be paid
// in full, so the ability can't be activated with too few library cards.

var millCostRE = regexp.MustCompile(`^mill (a|an|one|two|three|four|five|six|seven|eight|nine|ten|\d+) cards?$`)

// millCostCount: the number of cards an ability's mill cost mills (0 when
// it has none).
func millCostCount(act *gameast.Activated) int {
	if act == nil {
		return 0
	}
	n := 0
	for _, ex := range act.Cost.Extra {
		m := millCostRE.FindStringSubmatch(strings.ToLower(strings.TrimSpace(ex)))
		if m == nil {
			continue
		}
		if k, ok := gyCountWords[m[1]]; ok {
			n += k
		} else if k, ok := atoiSafe(m[1]); ok && k > 0 {
			n += k
		}
	}
	return n
}

// resolveManaColorChoice resolves a Choice whose every option is a fixed
// AddMana ("Add {G}, {W}, or {U}") by adding the option that covers the
// most of the controller's uncovered pips (the first on a tie). Returns
// false for any other Choice.
func resolveManaColorChoice(gs *GameState, src *Permanent, e *gameast.Choice) bool {
	if gs == nil || src == nil || len(e.Options) < 2 || src.Controller < 0 || src.Controller >= len(gs.Seats) {
		return false
	}
	var bundles [][]string
	var opts []*gameast.AddMana
	for _, opt := range e.Options {
		am, ok := opt.(*gameast.AddMana)
		if !ok {
			return false
		}
		b := fixedManaBundle(am)
		if len(b) == 0 {
			return false
		}
		bundles = append(bundles, b)
		opts = append(opts, am)
	}
	seat := gs.Seats[src.Controller]
	want := seatManaWant(seat)
	floating := filterFloating(EnsureTypedPool(seat))
	best, bestScore := 0, -1
	for i, b := range bundles {
		score := 0
		left := want
		for _, c := range b {
			slot := letterToColorSlot(c)
			if slot < 0 {
				slot = manaSlotC
			}
			if left[slot]-floating[slot] > 0 {
				score++
				left[slot]--
			}
		}
		if score > bestScore {
			best, bestScore = i, score
		}
	}
	resolveAddMana(gs, src, opts[best])
	return true
}
