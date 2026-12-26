package gameengine

// SpellLandTap specifies a land and the color it will add for a proposed cast.
type SpellLandTap struct {
	Land  *Permanent
	Color string
}

// FixedLandSpellCost reports whether the planner can represent the printed
// cost without a choice about X, hybrid pips, or a different casting cost.
func FixedLandSpellCost(card *Card) bool {
	if card == nil || card.ManaCostString == "" || card.IsMDFC() ||
		ManaCostContainsX(card) || HasOverload(card) || HasPrototype(card) ||
		HasSurge(card) || HasSpectacle(card) || HasKickerKeyword(card) ||
		HasReplicate(card) || HasConspire(card) || HasCasualty(card) || HasBargain(card) ||
		HasBuyback(card) || HasSquad(card) {
		return false
	}
	req := ParseCostRequirements(card.ManaCostString)
	return len(req.Hybrid) == 0 && req.Soft == [6]int{}
}

// PlanFixedLandSpellPayment finds the land activations needed for a fixed
// printed cost. It neither activates mana abilities nor spends floating mana.
func PlanFixedLandSpellPayment(gs *GameState, seat *Seat, card *Card, cost int, lands []*Permanent, reserve *Permanent) ([]SpellLandTap, bool) {
	if !FixedLandSpellCost(card) {
		return nil, false
	}
	spendType := "noncreature"
	if cardHasType(card, "creature") {
		spendType = "creature"
	}
	return planFixedLandMana(gs, seat, card.ManaCostString, cost, spendType, lands, reserve)
}

func planFixedLandMana(gs *GameState, seat *Seat, mana string, cost int, spendType string, lands []*Permanent, reserve *Permanent) ([]SpellLandTap, bool) {
	if seat == nil || cost < 0 {
		return nil, false
	}
	pool := ColoredManaPool{}
	if seat.Mana != nil {
		pool = *seat.Mana
	}
	if pool.Any != 0 || len(pool.Restricted) != 0 || seat.ManaPool > pool.Total() {
		return nil, false
	}
	if _, ok := printedManaPayment(pool, mana, cost, spendType); ok {
		return nil, true
	}

	floating := [6]int{pool.W, pool.U, pool.B, pool.R, pool.G, pool.C}
	var pips []int
	for slot, required := range ParseCostRequirements(mana).Pure {
		for range max(0, required-floating[slot]) {
			pips = append(pips, slot)
		}
	}

	var sources []*Permanent
	var masks []uint8
	for _, land := range lands {
		if land == nil || land.Card == nil || land == reserve || land.Tapped || land.PhasedOut ||
			land.Controller != seat.Idx || !land.IsLand() {
			continue
		}
		mask, colorless := landProducedProfileOn(gs, land)
		if colorless {
			mask |= 1 << manaSlotC
		}
		if mask != 0 {
			sources = append(sources, land)
			masks = append(masks, mask)
		}
	}
	if len(pips) > len(sources) || pool.Total()+len(sources) < cost {
		return nil, false
	}

	// A land can satisfy only one pip. When a later pip needs an already
	// assigned land, try moving its earlier pip to a different source.
	assigned := make([]int, len(sources))
	for i := range assigned {
		assigned[i] = -1
	}
	var match func(int, []bool) bool
	match = func(pip int, seen []bool) bool {
		bit := uint8(1 << pips[pip])
		for i, mask := range masks {
			if seen[i] || mask&bit == 0 {
				continue
			}
			seen[i] = true
			if assigned[i] == -1 || match(assigned[i], seen) {
				assigned[i] = pip
				return true
			}
		}
		return false
	}
	for i := range pips {
		if !match(i, make([]bool, len(sources))) {
			return nil, false
		}
	}

	colors := [6]string{"W", "U", "B", "R", "G", "C"}
	var plan []SpellLandTap
	for i, pip := range assigned {
		if pip >= 0 {
			plan = append(plan, SpellLandTap{Land: sources[i], Color: colors[pips[pip]]})
		}
	}
	for i, pip := range assigned {
		if pool.Total()+len(plan) >= cost {
			break
		}
		if pip >= 0 {
			continue
		}
		for slot, color := range colors {
			if masks[i]&(1<<slot) != 0 {
				plan = append(plan, SpellLandTap{Land: sources[i], Color: color})
				break
			}
		}
	}
	for _, tap := range plan {
		pool.Add(tap.Color, 1)
	}
	if _, ok := printedManaPayment(pool, mana, cost, spendType); !ok {
		return nil, false
	}
	return plan, true
}
