package gameengine

import (
	"sort"
	"strings"
)

// PayConvoke taps n untapped creatures seatIdx controls to pay that much
// of card's cost (CR 702.51a). Creatures that can't attack this turn
// (summoning sick) go first, then the lowest power. Returns how many were
// tapped.
func PayConvoke(gs *GameState, seatIdx int, card *Card, n int) int {
	if gs == nil || n <= 0 || seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil {
		return 0
	}
	var cands []*Permanent
	for _, p := range gs.Seats[seatIdx].Battlefield {
		if p != nil && !p.PhasedOut && !p.Tapped && p.IsCreature() {
			cands = append(cands, p)
		}
	}
	sort.SliceStable(cands, func(i, j int) bool {
		if cands[i].SummoningSick != cands[j].SummoningSick {
			return cands[i].SummoningSick
		}
		return gs.PowerOf(cands[i]) < gs.PowerOf(cands[j])
	})
	tapped := 0
	var names []string
	for _, p := range cands {
		if tapped >= n {
			break
		}
		p.Tapped = true
		tapped++
		if p.Card != nil {
			names = append(names, p.Card.DisplayName())
		}
	}
	if tapped > 0 {
		name := ""
		if card != nil {
			name = card.DisplayName()
		}
		gs.LogEvent(Event{
			Kind:   "convoke",
			Seat:   seatIdx,
			Source: name,
			Amount: tapped,
			Details: map[string]interface{}{
				"tapped": names,
				"rule":   "702.51a",
			},
		})
	}
	return tapped
}

// convokeAsMana pays n of card's cost by tapping n untapped creatures
// seatIdx controls (CR 702.51a). Each creature pays for one generic mana
// or one mana of one of its colours, so convoke can pay coloured pips:
// Hour of Reckoning's {W}{W}{W} from seven white Soldiers. The creatures
// are chosen first for the coloured pips the pool can't pay, then by
// PayConvoke's order; their payment is placed in the pool as the matching
// mana (no mana ability, no mana event) so the printed-cost payment that
// follows spends it. Returns false, tapping nothing, when n creatures
// can't be found or a coloured pip would stay unpaid.
func convokeAsMana(gs *GameState, seatIdx int, card *Card, n int) bool {
	if gs == nil || card == nil || n <= 0 || seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil {
		return false
	}
	seat := gs.Seats[seatIdx]
	var cands []*Permanent
	for _, p := range seat.Battlefield {
		if p != nil && !p.PhasedOut && !p.Tapped && gs.IsCreatureOf(p) {
			cands = append(cands, p)
		}
	}
	if len(cands) < n {
		return false
	}
	sort.SliceStable(cands, func(i, j int) bool {
		if cands[i].SummoningSick != cands[j].SummoningSick {
			return cands[i].SummoningSick
		}
		return gs.PowerOf(cands[i]) < gs.PowerOf(cands[j])
	})
	pool := EnsureTypedPool(seat)
	have := [5]int{pool.W, pool.U, pool.B, pool.R, pool.G}
	letters := [5]string{"W", "U", "B", "R", "G"}
	req := ParseCostRequirements(card.ManaCostString)
	anyLeft := pool.Any
	used := make([]bool, len(cands))
	var paid [6]int // W U B R G C
	chosen := 0
	for slot := 0; slot < 5; slot++ {
		missing := req.Pure[slot] - req.Soft[slot] - have[slot]
		for ; missing > 0 && anyLeft > 0; missing-- {
			anyLeft--
		}
		for ; missing > 0; missing-- {
			found := false
			for i, p := range cands {
				if used[i] || chosen >= n {
					continue
				}
				for _, c := range gs.ColorsOf(p) {
					if strings.EqualFold(c, letters[slot]) {
						found = true
						break
					}
				}
				if found {
					used[i] = true
					paid[slot]++
					chosen++
					break
				}
			}
			if !found {
				return false
			}
		}
	}
	for i := range cands {
		if chosen >= n {
			break
		}
		if !used[i] {
			used[i] = true
			paid[5]++
			chosen++
		}
	}
	if chosen < n {
		return false
	}
	var names []string
	for i, p := range cands {
		if used[i] {
			p.Tapped = true
			if p.Card != nil {
				names = append(names, p.Card.DisplayName())
			}
		}
	}
	pool.W += paid[0]
	pool.U += paid[1]
	pool.B += paid[2]
	pool.R += paid[3]
	pool.G += paid[4]
	pool.C += paid[5]
	seat.ManaPool = pool.Total()
	gs.LogEvent(Event{
		Kind:   "convoke",
		Seat:   seatIdx,
		Source: card.DisplayName(),
		Amount: n,
		Details: map[string]interface{}{
			"tapped": names,
			"rule":   "702.51a",
		},
	})
	return true
}
