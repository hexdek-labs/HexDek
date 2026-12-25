package gameengine

import "sort"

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
