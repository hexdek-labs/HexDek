package gameengine

// payPrintedSpellMana commits the payment only after every required pip
// can be paid. Free and alternative costs use their own cast paths.
// Phyrexian pips are paid with mana of their colour or 2 life each (CR
// 107.4f), never with other mana (phyrexian_activation.go).
func payPrintedSpellMana(gs *GameState, seat *Seat, card *Card, cost int) bool {
	pool := EnsureTypedPool(seat)
	// K'rrik: {B} pips its controller may pay with life are Phyrexian
	// (pay_life_for_color.go).
	costStr := card.ManaCostString
	if gs != nil && seat != nil {
		costStr = spellCostWithLifePips(gs, seat.Idx, card)
	}
	if mc := manaCostFromString(costStr); manaCostHasPhyrexian(mc) {
		payStr, lifePips, ok := planPhyrexianPips(seat, mc)
		if !ok {
			return false
		}
		payment, ok := printedManaPayment(*pool, payStr, cost-lifePips, spellTypeForPool(pool, card))
		if !ok {
			return false
		}
		*pool = payment
		seat.ManaPool = pool.Total()
		if lifePips > 0 && gs != nil {
			gs.Legality.NotePhyrexianLife(seat.Idx, lifePips)
			LoseLife(gs, seat.Idx, 2*lifePips, card.DisplayName())
			gs.LogEvent(Event{
				Kind:   "pay_life",
				Seat:   seat.Idx,
				Amount: 2 * lifePips,
				Source: card.DisplayName(),
				Details: map[string]interface{}{
					"reason": "phyrexian_mana",
					"rule":   "107.4f",
				},
			})
		}
		return true
	}
	payment, ok := printedSpellPayment(*pool, card, cost)
	if !ok {
		return false
	}
	*pool = payment
	seat.ManaPool = pool.Total()
	return true
}

func printedSpellPayment(pool ColoredManaPool, card *Card, cost int) (ColoredManaPool, bool) {
	return printedManaPayment(pool, card.ManaCostString, cost, spellTypeForPool(&pool, card))
}

func printedManaPayment(pool ColoredManaPool, mana string, cost int, spendType string) (ColoredManaPool, bool) {
	req := ParseCostRequirements(mana)
	payment := pool
	payment.Restricted = append([]RestrictedMana(nil), pool.Restricted...)
	remaining := cost
	colors := []string{"W", "U", "B", "R", "G", "C"}
	for slot, count := range req.Pure {
		for range count - req.Soft[slot] {
			if remaining == 0 || PayColoredPip(&payment, colors[slot], spendType) == "" {
				return ColoredManaPool{}, false
			}
			remaining--
		}
	}
	for _, mask := range req.Hybrid {
		paid := false
		for slot, color := range colors[:5] {
			if mask&(1<<slot) != 0 && PayColoredPip(&payment, color, spendType) != "" {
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
		if debitGenericPip(&payment, spendType) == "" {
			return ColoredManaPool{}, false
		}
	}
	return payment, true
}

// poolSpendBreakdown reports, per bucket, how much mana left the pool
// between before and after (for pay_mana event details).
func poolSpendBreakdown(before, after ColoredManaPool) map[string]int {
	out := map[string]int{}
	for _, b := range []struct {
		name string
		n    int
	}{
		{"W", before.W - after.W}, {"U", before.U - after.U}, {"B", before.B - after.B},
		{"R", before.R - after.R}, {"G", before.G - after.G}, {"C", before.C - after.C},
		{"any", before.Any - after.Any},
	} {
		if b.n > 0 {
			out[b.name] = b.n
		}
	}
	return out
}
