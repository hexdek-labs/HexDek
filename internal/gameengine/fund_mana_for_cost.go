package gameengine

import "sort"

// FundManaForCost taps the seat's untapped mana sources, one at a time,
// until its floating pool can pay cost (a mana cost string such as
// "{1}{U}{U}", may be empty) with mana value total. It does not pay. Lands
// that make a needed colour go first (those making the fewest colours
// first), then the other lands (least flexible first), then mana artifacts,
// then other mana abilities (creatures). It returns whether the pool can
// pay; on false it may have tapped sources.
//
// The tournament driver floats all of its mana before it casts; a scripted
// caller (the rules-board harness in internal/masbench) instead taps what a
// cast needs, so a board can check which permanents ended up tapped.
func FundManaForCost(gs *GameState, seat *Seat, cost string, total int, spell *Card) bool {
	if gs == nil || seat == nil {
		return false
	}
	if total <= 0 {
		return true
	}
	enough := func() bool {
		p := EnsureTypedPool(seat)
		return seat.ManaPool >= total && (cost == "" || CanSupplyColoredPipsForCost(p, cost))
	}
	if enough() {
		return true
	}
	if spell == nil {
		spell = &Card{Name: "cost", ManaCostString: cost, CMC: total}
	}
	if cost != "" {
		tapLandsForColoredPips(gs, seat, cost)
		if enough() {
			return true
		}
	}
	var lands []*Permanent
	for _, p := range seat.Battlefield {
		if p != nil && !p.Tapped && !p.PhasedOut && p.IsLand() {
			lands = append(lands, p)
		}
	}
	sort.SliceStable(lands, func(i, j int) bool {
		return LandColorFlexibility(gs, lands[i]) < LandColorFlexibility(gs, lands[j])
	})
	for _, p := range lands {
		if p.Tapped {
			continue
		}
		TapLandForMana(gs, seat, p, spell)
		if enough() {
			return true
		}
	}
	snapshot := append([]*Permanent(nil), seat.Battlefield...)
	for _, p := range snapshot {
		if p == nil || p.Tapped || p.PhasedOut || p.IsLand() {
			continue
		}
		if pips, _ := responseArtifactMana(gs, seat, p); pips > 0 || IsArtifactOnly(p) {
			if _, applied := ApplyArtifactMana(gs, seat, p); applied && enough() {
				return true
			}
		}
	}
	for _, p := range snapshot {
		if p == nil || p.Tapped || p.PhasedOut || p.IsLand() {
			continue
		}
		if TapNonlandManaSource(gs, seat, p) && enough() {
			return true
		}
	}
	return enough()
}
