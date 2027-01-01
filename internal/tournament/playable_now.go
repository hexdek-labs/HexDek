package tournament

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Playable is one thing a player could play or cast right now.
type Playable struct {
	Name string
	Kind string // land, spell, commander
	X    bool   // the cost has X
	From string // zone when not the hand
}

// PlayableNow lists what seatIdx could play or cast and pay for right now
// (the MAS game recorder's main_end record): a land while a land drop is
// left, and spells in hand or commanders in the command zone whose total
// cost its floating mana plus untapped mana sources cover, colours
// included. It only reads the game.
func PlayableNow(gs *gameengine.GameState, seatIdx int) []Playable {
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil {
		return nil
	}
	seat := gs.Seats[seatIdx]
	var out []Playable
	landOK := canPlayAnotherLand(gs, seatIdx)
	est := gameengine.AvailableResponseManaEstimate(gs, seat)
	for _, c := range seat.Hand {
		if c == nil {
			continue
		}
		if cardHasTypeString(c, "land") {
			if landOK {
				out = append(out, Playable{Name: frontName(c), Kind: "land"})
			}
			continue
		}
		cost := gameengine.CalculateTotalCost(gs, c, seatIdx)
		if gameengine.CanPayCounterResponse(est, c, cost, false) {
			out = append(out, Playable{Name: frontName(c), Kind: "spell", X: strings.Contains(strings.ToUpper(c.ManaCostString), "{X}")})
		}
	}
	for _, c := range seat.CommandZone {
		if c == nil || !gameengine.IsCommanderCard(gs, seatIdx, c) {
			continue
		}
		cost := gameengine.CalculateTotalCost(gs, c, seatIdx)
		if gameengine.CanPayCounterResponse(est, c, cost, false) {
			out = append(out, Playable{Name: frontName(c), Kind: "commander", From: "command"})
		}
	}
	return out
}

func frontName(c *gameengine.Card) string {
	n := c.DisplayName()
	if i := strings.Index(n, " // "); i > 0 {
		return n[:i]
	}
	return n
}

func cardHasTypeString(c *gameengine.Card, t string) bool {
	for _, x := range c.Types {
		if strings.EqualFold(x, t) {
			return true
		}
	}
	return false
}
