package gameengine

// PlannedLandTap is one mana source in a prospective opening payment.
type PlannedLandTap struct {
	Land  *Permanent
	Color string
}

// PlanOpeningLandPayment finds a payment for a cheap opening spell using
// floating mana and untapped lands. It also accepts a prospective land when
// the pilot is comparing land drops. It never taps lands or spends mana.
func PlanOpeningLandPayment(gs *GameState, seat *Seat, card *Card, lands []*Permanent, reserve *Permanent) ([]PlannedLandTap, bool) {
	cost := CalculateTotalCost(gs, card, seat.Idx)
	if cost <= 0 || cost > 2 || card.ManaCostString == "" || ManaCostContainsX(card) {
		return nil, false
	}
	pool := ColoredManaPool{}
	if seat.Mana != nil {
		pool = *seat.Mana
	}
	pool.Any += max(0, seat.ManaPool-pool.Total())
	var plan []PlannedLandTap
	var search func(ColoredManaPool, int, int) bool
	search = func(projected ColoredManaPool, start, left int) bool {
		if _, ok := printedSpellPayment(projected, card, cost); ok {
			return true
		}
		if left == 0 {
			return false
		}
		for i := start; i < len(lands); i++ {
			land := lands[i]
			if land == nil || land == reserve || land.Tapped || land.PhasedOut ||
				land.Controller != seat.Idx || !land.IsLand() {
				continue
			}
			for _, color := range []string{"W", "U", "B", "R", "G", "C"} {
				if !landCanProduceColorOn(gs, land, color) {
					continue
				}
				next := projected
				if b := cachedLandManaProfile(land.Card).bundle; len(b) > 1 && bundleHas(b, color) && !LandManaOverridden(gs, land) {
					// A bounce land's tap adds its whole bundle.
					for _, c := range b {
						next.Add(c, 1)
					}
				} else {
					next.Add(color, 1)
				}
				plan = append(plan, PlannedLandTap{Land: land, Color: color})
				if search(next, i+1, left-1) {
					return true
				}
				plan = plan[:len(plan)-1]
			}
		}
		return false
	}
	for limit := 0; limit <= cost; limit++ {
		if search(pool, 0, limit) {
			return plan, true
		}
	}
	return nil, false
}

func bundleHas(bundle []string, color string) bool {
	for _, c := range bundle {
		if c == color {
			return true
		}
	}
	return false
}
