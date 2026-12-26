package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// counter_unless_discard.go — "Counter target spell unless its controller
// discards their hand." (Perplex; tape r13 g1203 #533: the exporter drops
// the rider, the CounterSpell has no unless cost, and Perplex countered
// Blasphemous Act outright without offering the discard.)
//
// The target spell's controller chooses. Heuristic: discard when the hand
// is empty (free) or holds no more cards than the spell's mana value; the
// spell then resolves. Otherwise the spell is countered.

const counterUnlessDiscardHand = "unless its controller discards their hand"

// resolveCounterUnlessDiscardHand handles the Perplex rider. It returns
// false (doing nothing) when the node's text has no such rider.
func resolveCounterUnlessDiscardHand(gs *GameState, src *Permanent, e *gameast.CounterSpell) bool {
	if !strings.Contains(strings.ToLower(resolvingNodeRaw(gs, e)), counterUnlessDiscardHand) {
		return false
	}
	casterSeat := controllerSeat(src)
	target := findGenericCounterTarget(gs, casterSeat, e.Target)
	if target == nil || spellCannotBeCountered(target) {
		// No target or uncounterable: the generic path logs the outcome.
		ResolveCounterSpellGeneric(gs, casterSeat, e)
		return true
	}
	seat := target.Controller
	if seat >= 0 && seat < len(gs.Seats) && gs.Seats[seat] != nil {
		hand := len(gs.Seats[seat].Hand)
		mv := 0
		if target.Card != nil {
			mv = target.Card.CMC
		}
		if hand == 0 || hand <= mv {
			n := discardN(gs, seat, hand, "")
			gs.LogEvent(Event{
				Kind:   "counter_spell_paid",
				Seat:   seat,
				Source: sourceName(src),
				Details: map[string]interface{}{
					"unless":      "discard_hand",
					"discarded":   n,
					"target_card": stackItemName(target),
				},
			})
			return true
		}
	}
	ResolveCounterSpellGeneric(gs, casterSeat, e)
	return true
}
