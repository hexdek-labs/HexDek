package gameengine

import "strings"

// may_play_exiled.go — "[exile …]. You may play that card this turn / for
// as long as it remains exiled / until the end of your next turn"
// (may_play_exiled, 60 corpus nodes: Primordial Mist, Jaya Fiery
// Negotiator …; play_exiled_cards: Outpost Siege's printed text …).
//
// Both kinds had no resolve case: the preceding item exiled a card and the
// grant to play it never happened (parser_gap). The grant targets the most
// recently exiled card in the controller's exile — the card the preceding
// clause of the same ability just exiled — through the same ZoneCastGrant
// the residual impulse matcher uses.

func resolveMayPlayExiled(gs *GameState, src *Permanent, arg string) bool {
	seat := controllerSeat(src)
	if gs == nil || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	if strings.EqualFold(strings.TrimSpace(arg), "while_exiled") && len(exiledThisResolution(gs)) > 0 {
		// #1190: what this resolution exiled, in whichever pile it went.
		grantRemainsExiled(gs, src, "you may play that card for as long as it remains exiled")
		return true
	}
	exile := gs.Seats[seat].Exile
	if len(exile) == 0 || exile[len(exile)-1] == nil {
		return true // nothing was exiled: nothing to grant (not a gap)
	}
	duration := "until_end_of_turn"
	switch strings.ToLower(strings.TrimSpace(arg)) {
	case "while_exiled":
		// Outlives the source; ends when the card leaves exile (#1190).
		duration = GrantWhileInZone
	case "until_end_of_next_turn":
		duration = "until_end_of_next_turn"
	}
	grantPlayOnCard(gs, src, seat, exile[len(exile)-1], duration)
	return true
}
