package gameengine

// payPrintedSpellMana commits the payment only after every required pip
// can be paid. Free and alternative costs use their own cast paths.
func payPrintedSpellMana(seat *Seat, card *Card, cost int) bool {
	pool := EnsureTypedPool(seat)
	payment, ok := printedSpellPayment(*pool, card, cost)
	if !ok {
		return false
	}
	*pool = payment
	seat.ManaPool = pool.Total()
	return true
}

func printedSpellPayment(pool ColoredManaPool, card *Card, cost int) (ColoredManaPool, bool) {
	req := ParseCostRequirements(card.ManaCostString)
	payment := pool
	payment.Restricted = append([]RestrictedMana(nil), pool.Restricted...)
	spellType := "noncreature"
	if cardHasType(card, "creature") {
		spellType = "creature"
	}
	remaining := cost
	colors := []string{"W", "U", "B", "R", "G", "C"}
	for slot, count := range req.Pure {
		for range count - req.Soft[slot] {
			if remaining == 0 || PayColoredPip(&payment, colors[slot], spellType) == "" {
				return ColoredManaPool{}, false
			}
			remaining--
		}
	}
	for _, mask := range req.Hybrid {
		paid := false
		for slot, color := range colors[:5] {
			if mask&(1<<slot) != 0 && PayColoredPip(&payment, color, spellType) != "" {
				paid = true
				break
			}
		}
		if !paid || remaining == 0 {
			return ColoredManaPool{}, false
		}
		remaining--
	}
	for range remaining {
		if debitGenericPip(&payment, spellType) == "" {
			return ColoredManaPool{}, false
		}
	}
	return payment, true
}
