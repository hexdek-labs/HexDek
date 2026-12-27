package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// cumulative_upkeep_cost.go — the printed cost of cumulative upkeep.
//
// The upkeep step ran cumulative upkeep only for a permanent carrying the
// "cumulative_upkeep_cost" flag, and only Tombstone Stairwell's handler set
// it. Every other "Cumulative upkeep {N}" card (Prismatic Circle, Illusionary
// Terrain, Arctic Wolves, Breath of Dreams, ...) and every "Cumulative
// upkeep—Pay N life" card (Gallowbraid, Dystopia, Morinfen, Inner Sanctum)
// never got an age counter and never paid. The cost is read from the
// parsed keyword: a mana cost ("cumulative upkeep" with a "{..}" argument)
// or a life payment ("cumulative upkeep-pay" with "pay N life"). Other
// cumulative upkeep costs (draw a card, discard, a -1/-1 counter, ...) are
// not modelled here and stay as before.

// cumulativeUpkeepCost is one age counter's worth of a cumulative upkeep
// cost: a mana cost string or an amount of life.
type cumulativeUpkeepCost struct {
	mana string
	life int
}

// cumulativeUpkeepCostOf reads the printed cumulative upkeep cost from the
// card's AST. ok is false when the card has no cumulative upkeep keyword
// whose cost is mana or life.
func cumulativeUpkeepCostOf(card *Card) (cumulativeUpkeepCost, bool) {
	if card == nil || card.AST == nil {
		return cumulativeUpkeepCost{}, false
	}
	for _, ab := range card.AST.Abilities {
		kw, isKw := ab.(*gameast.Keyword)
		if !isKw || kw == nil {
			continue
		}
		name := strings.ToLower(strings.TrimSpace(kw.Name))
		switch name {
		case "cumulative upkeep":
			if len(kw.Args) != 1 {
				continue
			}
			s, isStr := kw.Args[0].(string)
			if !isStr || !isManaSymbolString(s) {
				continue
			}
			// Snow mana ({S}) is paid as generic mana here.
			s = strings.ReplaceAll(strings.ReplaceAll(s, "{s}", "{1}"), "{S}", "{1}")
			return cumulativeUpkeepCost{mana: s}, true
		case "cumulative upkeep-pay":
			raw := strings.ToLower(kw.Raw)
			if len(kw.Args) != 1 || !strings.HasSuffix(strings.TrimSpace(raw), " life") {
				continue
			}
			n := 0
			switch v := kw.Args[0].(type) {
			case int:
				n = v
			case float64:
				n = int(v)
			}
			if n > 0 {
				return cumulativeUpkeepCost{life: n}, true
			}
		}
	}
	return cumulativeUpkeepCost{}, false
}

// isManaSymbolString: s is one or more "{..}" symbols and nothing else.
func isManaSymbolString(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" || s[0] != '{' {
		return false
	}
	for s != "" {
		if s[0] != '{' {
			return false
		}
		end := strings.IndexByte(s, '}')
		if end <= 1 {
			return false
		}
		s = s[end+1:]
	}
	return true
}

// hasCumulativeUpkeep: the upkeep step should run cumulative upkeep for p.
// A per-card upkeep handler that runs its own cumulative upkeep (Mystic
// Remora, Glacial Chasm, Braid of Fire) owns it unless the handler opted
// into the generic path by setting the flag (Tombstone Stairwell).
func hasCumulativeUpkeep(p *Permanent) bool {
	if p == nil || p.Card == nil {
		return false
	}
	if p.Flags != nil && p.Flags["cumulative_upkeep_cost"] > 0 {
		return true
	}
	if _, ok := cumulativeUpkeepCostOf(p.Card); !ok {
		return false
	}
	return HasTriggerHook == nil || !HasTriggerHook(p.Card.DisplayName(), "upkeep_controller")
}

// FundAndPayManaCost pays a mana cost string outside the main phase,
// tapping the seat's untapped sources as needed. Each coloured pip needs
// mana of its colour (CR 107.4a). It returns false without tapping when the
// seat's sources can't cover the cost.
func FundAndPayManaCost(gs *GameState, seat *Seat, cost, reason, cardName string) bool {
	total := cmcFromManaCostString(cost)
	if !activationHasColoredPips(cost) {
		return FundAndPayGenericCost(gs, seat, total, reason, cardName)
	}
	if gs == nil || seat == nil {
		return false
	}
	need := &Card{Name: cardName, ManaCostString: cost, CMC: total}
	if !canPayColoredCost(AvailableResponseManaEstimate(gs, seat), need, total) {
		return false
	}
	tapLandsForColoredPips(gs, seat, cost)
	if !fundResponseMana(gs, seat, total, need, &responseManaTrace{}) {
		return false
	}
	p := EnsureTypedPool(seat)
	if !CanSupplyColoredPipsForCost(p, cost) {
		RerouteFloatFor(gs, seat, cost)
		p = EnsureTypedPool(seat)
	}
	paid, ok := printedManaPayment(*p, cost, total, "ability")
	if !ok {
		return false
	}
	*p = paid
	seat.ManaPool -= total
	SyncManaAfterSpend(seat)
	gs.LogEvent(Event{
		Kind:   "pay_mana",
		Seat:   seat.Idx,
		Source: cardName,
		Amount: total,
		Details: map[string]interface{}{
			"reason": reason,
			"cost":   cost,
		},
	})
	return true
}

// tapLandsForColoredPips taps, for each single-colour pip of cost the pool
// doesn't already hold, an untapped land that makes that colour (lands
// making the fewest colours first), so the generic funding pass doesn't
// spend a Mountain where the cost needs the only Island.
func tapLandsForColoredPips(gs *GameState, seat *Seat, cost string) {
	req := ParseCostRequirements(cost)
	letters := [5]string{"W", "U", "B", "R", "G"}
	for slot := 0; slot < 5; slot++ {
		p := EnsureTypedPool(seat)
		have := [5]int{p.W, p.U, p.B, p.R, p.G}[slot]
		for need := req.Pure[slot] - req.Soft[slot] - have; need > 0; need-- {
			var best *Permanent
			bestBits := 99
			for _, l := range seat.Battlefield {
				if l == nil || l.Tapped || l.PhasedOut || !l.IsLand() {
					continue
				}
				mask, _ := landProducedProfileOn(gs, l)
				if mask&slotToBit(slot) == 0 {
					continue
				}
				if b := bitsSet(mask); b < bestBits {
					best, bestBits = l, b
				}
			}
			if best == nil || !TapLandForColor(gs, seat, best, letters[slot]) {
				break
			}
		}
	}
}
