package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// land_played_triggers.go — "Whenever an opponent plays a land, ..."
// (Burgeoning, Dirtcowl Wurm, Hidden Stag; event opp_landfall). Playing a
// land is the special action (CR 305.1), not any land entering, and no
// dispatcher fired these, so Burgeoning never put a land onto the
// battlefield. The land play calls FireLandPlayedTriggers.

// FireLandPlayedTriggers fires the land-played abilities of every
// permanent whose controller is an opponent of the player who played land.
func FireLandPlayedTriggers(gs *GameState, playerSeat int, land *Permanent) {
	if gs == nil || land == nil {
		return
	}
	for _, seatIdx := range APNAPOrder(gs) {
		if seatIdx == playerSeat {
			continue
		}
		s := gs.Seats[seatIdx]
		if s == nil || s.Lost {
			continue
		}
		for _, p := range append([]*Permanent(nil), s.Battlefield...) {
			if p == nil || p.Card == nil || p.Card.AST == nil || p.PhasedOut || gs.HasLostAllAbilities(p) {
				continue
			}
			for _, ab := range p.Card.AST.Abilities {
				tr, ok := ab.(*gameast.Triggered)
				if !ok || tr.Effect == nil || !strings.EqualFold(tr.Trigger.Event, "opp_landfall") {
					continue
				}
				withTriggerEventObject(gs, land, func() {
					PushTriggeredAbilityNode(gs, p, tr)
				})
				if gs.CheckEnd() {
					return
				}
			}
		}
	}
}
