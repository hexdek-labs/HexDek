package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// equipment_unattached.go — "Whenever this Equipment becomes unattached
// from a permanent, sacrifice that permanent." (Grafted Exoskeleton,
// Grafted Wargear, Stitcher's Graft).
//
// The trigger's event (equipment_attach_state_change) was aliased to
// "equip", which nothing fires, so moving the Equipment to another
// creature never made the old one be sacrificed. Equipping it to a new
// creature unattaches it from the old one (CR 701.3a, 701.3d); the
// trigger's "that permanent" is the creature it left.

func isBecomesUnattachedTrigger(t *gameast.Triggered) bool {
	return t != nil && t.Effect != nil && EventEquals(t.Trigger.Event, "equipment_attach_state_change") &&
		strings.Contains(strings.ToLower(t.Raw), "becomes unattached")
}

// fireBecomesUnattached triggers equipment's "becomes unattached from a
// permanent" abilities for leaving prev.
func fireBecomesUnattached(gs *GameState, equipment, prev *Permanent) {
	if gs == nil || equipment == nil || prev == nil || equipment.Card == nil || equipment.Card.AST == nil || gs.HasLostAllAbilities(equipment) {
		return
	}
	for _, ab := range equipment.Card.AST.Abilities {
		t, ok := ab.(*gameast.Triggered)
		if !ok || !isBecomesUnattachedTrigger(t) {
			continue
		}
		withTriggerEventPerm(gs, prev.Controller, 0, prev, func() { PushTriggeredAbilityNode(gs, equipment, t) })
	}
}
