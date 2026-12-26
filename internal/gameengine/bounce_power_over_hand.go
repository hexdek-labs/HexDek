package gameengine

import "strings"

// bounce_power_over_hand.go — Noetic Scales: "At the beginning of each
// player's upkeep, return to its owner's hand each creature that player
// controls with power greater than the number of cards in their hand."
// The sentence exports as a return_effect residual, which bounced ONE
// creature picked by the generic Bounce default (regardless of power) —
// in a 4-player game a Grizzly Bears was bounced with three cards in its
// controller's hand. "That player" is the upkeep's active player (the
// trigger's event player); the set is fixed against their hand size as
// the ability resolves, then returned simultaneously.

const bouncePowerOverHandText = "return to its owner's hand each creature that player controls with power greater than the number of cards in their hand"

func resolveBouncePowerOverHand(gs *GameState, src *Permanent, text string) bool {
	if strings.TrimSuffix(strings.ToLower(strings.TrimSpace(text)), ".") != bouncePowerOverHandText {
		return false
	}
	seat, ok := thatPlayerEventSeat(gs)
	if !ok {
		return true
	}
	s := gs.Seats[seat]
	hand := len(s.Hand)
	var victims []*Permanent
	for _, p := range s.Battlefield {
		if p != nil && !p.PhasedOut && gs.IsCreatureOf(p) && gs.PowerOf(p) > hand {
			victims = append(victims, p)
		}
	}
	for _, p := range victims {
		BouncePermanent(gs, p, src, "hand")
	}
	gs.LogEvent(Event{
		Kind:   "return_effect",
		Seat:   seat,
		Source: sourceName(src),
		Amount: len(victims),
		Details: map[string]interface{}{"shape": "power_over_hand_size"},
	})
	return true
}
