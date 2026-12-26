package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Dauntless Bodyguard (#1507)
//
// Oracle text:
//
//	As this creature enters, choose another creature you control.
//	Sacrifice this creature: The chosen creature gains indestructible
//	until end of turn.
//
// Both abilities export as untyped placeholders ("choose_effect" /
// "chosen creature gains kw eot"), so nothing was chosen and the sacrifice
// did nothing. The ETB handler remembers the chosen creature by timestamp;
// the activated handler (cost already paid by the engine) grants it
// indestructible until the cleanup step if it is still on the battlefield.
//
// Choice policy: the controller's creature with the highest power (the
// commander when tied), the one most worth protecting.

const dauntlessBodyguardChosenFlag = "dauntless_bodyguard_chosen_ts"

func init() {
	registerDauntlessBodyguard(Global())
	AddResetHook(registerDauntlessBodyguard)
}

func registerDauntlessBodyguard(r *Registry) {
	r.OnETB("Dauntless Bodyguard", dauntlessBodyguardETB)
	// The OnETB hook IS the "as this creature enters, choose" replacement;
	// the etb_as AST node must not also go on the stack (tape r11 g1002).
	r.OwnsETBTrigger("Dauntless Bodyguard")
	r.OnActivated("Dauntless Bodyguard", dauntlessBodyguardActivate)
}

func dauntlessBodyguardETB(gs *gameengine.GameState, perm *gameengine.Permanent) {
	if gs == nil || perm == nil || perm.Controller < 0 || perm.Controller >= len(gs.Seats) {
		return
	}
	seat := gs.Seats[perm.Controller]
	if seat == nil {
		return
	}
	var best *gameengine.Permanent
	bestPow := -1 << 30
	for _, p := range seat.Battlefield {
		if p == nil || p == perm || p.Card == nil || !p.IsCreature() {
			continue
		}
		pow := gs.PowerOf(p)
		if yawgmothIsCommander(gs, p) {
			pow += 100
		}
		if pow > bestPow {
			best, bestPow = p, pow
		}
	}
	if perm.Flags == nil {
		perm.Flags = map[string]int{}
	}
	if best == nil {
		delete(perm.Flags, dauntlessBodyguardChosenFlag)
		emitFail(gs, "dauntless_bodyguard_choose", "Dauntless Bodyguard", "no_other_creature", nil)
		return
	}
	perm.Flags[dauntlessBodyguardChosenFlag] = best.Timestamp
	emit(gs, "dauntless_bodyguard_choose", "Dauntless Bodyguard", map[string]interface{}{
		"seat":   perm.Controller,
		"chosen": best.Card.DisplayName(),
	})
}

func dauntlessBodyguardActivate(gs *gameengine.GameState, src *gameengine.Permanent, abilityIdx int, ctx map[string]interface{}) {
	if gs == nil || src == nil || src.Flags == nil {
		return
	}
	ts, ok := src.Flags[dauntlessBodyguardChosenFlag]
	if !ok {
		return
	}
	var chosen *gameengine.Permanent
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range s.Battlefield {
			if p != nil && p != src && p.Timestamp == ts {
				chosen = p
			}
		}
	}
	if chosen == nil || chosen.Card == nil {
		emitFail(gs, "dauntless_bodyguard_protect", "Dauntless Bodyguard", "chosen_creature_gone", nil)
		return
	}
	ellieIndestructibleUntilEOT(gs, chosen, src.Controller)
	emit(gs, "dauntless_bodyguard_protect", "Dauntless Bodyguard", map[string]interface{}{
		"seat":   src.Controller,
		"chosen": chosen.Card.DisplayName(),
	})
}
