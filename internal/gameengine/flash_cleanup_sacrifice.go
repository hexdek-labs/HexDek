package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// flash_cleanup_sacrifice.go — "You may cast this spell as though it had
// flash. If you cast it any time a sorcery couldn't have been cast, the
// controller of the permanent it becomes sacrifices it at the beginning of
// the next cleanup step." (Necromancy, Spider Climb, Soar, Parapet, Relic
// Ward, Armor of Thorns, Lightning Reflexes, Mystic Veil, Grave Servitude,
// Ward of Lights).
//
// The flash permission is read in legalityCardIsInstantSpeed. Here: the
// cast records whether a sorcery could have been cast then, and the
// permanent the spell becomes is sacrificed by its controller at the next
// cleanup step when it could not (CR 307.1, 514.3a, 603.7).

const offSorceryTimingKey = "cast_off_sorcery_timing"

// The exporter splits the sentence before "at the beginning of the next
// cleanup step" (that part becomes a trigger fragment), so both forms are
// read.
const cleanupSacrificeRider = "if you cast it any time a sorcery couldn't have been cast, the controller of the permanent it becomes sacrifices it"

// sorceryTimingNow reports whether seat could cast a sorcery right now:
// its own main phase, empty stack, not mid-resolution (CR 307.1).
func sorceryTimingNow(gs *GameState, seat int) bool {
	if gs == nil || seat != gs.Active || len(gs.Stack) > 0 {
		return false
	}
	if gs.Flags != nil && gs.Flags["_resolve_frame_depth"] > 0 {
		return false
	}
	switch gs.Phase {
	case "", "main", "precombat_main", "postcombat_main":
		return true
	}
	return false
}

func hasCleanupSacrificeRider(c *Card) bool {
	if c == nil || c.AST == nil {
		return false
	}
	for _, ab := range c.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok {
			continue
		}
		raw := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(st.Raw)), ".")
		if raw == cleanupSacrificeRider || raw == cleanupSacrificeRider+" at the beginning of the next cleanup step" {
			return true
		}
	}
	return false
}

// registerCleanupSacrifice schedules the sacrifice of perm at the next
// cleanup step when its spell was cast at a time a sorcery couldn't have
// been and the card carries the rider.
func registerCleanupSacrifice(gs *GameState, item *StackItem, perm *Permanent) {
	if gs == nil || item == nil || perm == nil || item.CostMeta == nil {
		return
	}
	if off, _ := item.CostMeta[offSorceryTimingKey].(bool); !off || !hasCleanupSacrificeRider(item.Card) {
		return
	}
	name := perm.Card.DisplayName()
	gs.RegisterDelayedTrigger(&DelayedTrigger{
		TriggerAt:       CleanupStepTrigger,
		ControllerSeat:  perm.Controller,
		SourceCardName:  name,
		SourceTimestamp: perm.Timestamp,
		EffectFn: func(gs *GameState) {
			if !permOnBattlefield(gs, perm) {
				return
			}
			SacrificePermanent(gs, perm, "cast_off_sorcery_timing")
		},
	})
}
