package gameengine

import "strings"

// residual_commander_to_hand.go — "{T}, Sacrifice this land: Put your
// commander into your hand from the command zone." (Command Beacon; tape
// r6 g503 #314). The effect exported as a parsed_effect_residual and
// resolved doing nothing, so the commander stayed in the command zone.
//
// With partner commanders both in the command zone, the controller chooses
// one: the first listed.

func resolveCommanderToHandResidual(gs *GameState, src *Permanent, raw string) bool {
	t := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), ".")
	if t != "put your commander into your hand from the command zone" {
		return false
	}
	seat := controllerSeat(src)
	if item := gs.currentResolution(); item != nil && item.Source == src && (item.Kind == "activated" || item.Kind == "triggered") {
		seat = item.Controller
	}
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return true
	}
	for _, c := range gs.Seats[seat].CommandZone {
		if c == nil || !IsCommanderCard(gs, seat, c) {
			continue
		}
		MoveCard(gs, c, seat, "command_zone", "hand", "commander_to_hand")
		return true
	}
	return true // no commander in the command zone: nothing to put
}
