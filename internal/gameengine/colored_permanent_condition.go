package gameengine

import (
	"github.com/hexdek/hexdek/internal/gameast"
	"strings"
)

// A color condition uses effective colors, not the printed card, and phased
// out permanents do not exist for this purpose (CR 613.1e, 702.26b).
// Reuse the existing you_control condition rather than inventing a new
// condition kind for this card. Only the exact colored-permanent filter
// needs the layer-aware path; other existing filters are unchanged.
func coloredPermanentCondition(c *gameast.Condition) (string, bool) {
	if c == nil || c.Kind != "you_control" || len(c.Args) != 1 {
		return "", false
	}
	filter, ok := c.Args[0].(string)
	if !ok {
		return "", false
	}
	words := strings.Fields(strings.ToLower(filter))
	if len(words) != 2 || words[1] != "permanent" {
		return "", false
	}
	color, ok := colorNames[words[0]]
	return color, ok
}

func controlsColoredPermanent(gs *GameState, seat int, color string) bool {
	if gs == nil || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil || SeatHasLeftGame(gs, seat) || gs.Seats[seat].Lost {
		return false
	}
	for _, p := range gs.Seats[seat].Battlefield {
		if p == nil || p.PhasedOut || p.Controller != seat {
			continue
		}
		for _, actual := range gs.ColorsOf(p) {
			if strings.EqualFold(actual, color) {
				return true
			}
		}
	}
	return false
}

// For this controller-dependent condition the ability's controller is the
// controller at formation, not the current controller of its source.
func evalInterveningIfOnStack(gs *GameState, item *StackItem, c *gameast.Condition) bool {
	if color, ok := coloredPermanentCondition(c); ok {
		return controlsColoredPermanent(gs, item.Controller, color)
	}
	return evalCondition(gs, item.Source, c)
}
