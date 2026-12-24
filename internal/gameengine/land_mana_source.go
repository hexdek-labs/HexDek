package gameengine

// LandCanProduceColor reports whether this land's printed mana profile
// includes the given color.
func LandCanProduceColor(card *Card, color string) bool {
	mask, colorless := landProducedProfile(card)
	for i, name := range []string{"W", "U", "B", "R", "G"} {
		if color == name {
			return mask&(1<<i) != 0
		}
	}
	return color == "C" && colorless
}

// TapLandForColor is used when the pilot has already committed to a specific pip.
func TapLandForColor(gs *GameState, seat *Seat, land *Permanent, color string) bool {
	if seat == nil || land == nil || land.Card == nil || land.Tapped || land.PhasedOut ||
		land.Controller != seat.Idx || !land.IsLand() || !LandCanProduceColor(land.Card, color) {
		return false
	}
	land.Tapped = true
	AddMana(gs, seat, color, 1, land.Card.DisplayName())
	return true
}

// TapLandForMana credits one color the land can actually produce. Prefer
// uncovered pips on a response or on spells in the active player's hand.
func TapLandForMana(gs *GameState, seat *Seat, land *Permanent, spell *Card) bool {
	if seat == nil || land == nil || land.Card == nil || land.Tapped || land.PhasedOut ||
		land.Controller != seat.Idx || !land.IsLand() {
		return false
	}
	mask, colorless := landProducedProfile(land.Card)
	if mask == 0 && !colorless {
		return false
	}
	pool := EnsureTypedPool(seat)
	floating := [6]int{pool.W, pool.U, pool.B, pool.R, pool.G, pool.C}
	var want [6]int
	if spell != nil {
		want = ParseCostRequirements(spell.ManaCostString).Pure
	} else {
		// The command zone counts too: a commander's pips are checked
		// when it is cast, so a dual land should pick a colour it needs.
		candidates := append(append([]*Card(nil), seat.Hand...), seat.CommandZone...)
		for _, card := range candidates {
			if card == nil {
				continue
			}
			req := ParseCostRequirements(card.ManaCostString)
			for slot, count := range req.Pure {
				want[slot] = max(want[slot], count)
			}
		}
	}
	selected, best := "", -1
	for slot, color := range []string{"W", "U", "B", "R", "G", "C"} {
		if (slot == manaSlotC && !colorless) || (slot != manaSlotC && mask&(1<<slot) == 0) {
			continue
		}
		score := max(0, want[slot]-floating[slot])
		if score > best {
			selected, best = color, score
		}
	}
	land.Tapped = true
	AddMana(gs, seat, selected, 1, land.Card.DisplayName())
	return true
}
