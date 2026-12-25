package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Alesha, Who Laughs at Fate — {1}{B}{R} Legendary Creature 2/2.
//
//	First strike
//	Whenever Alesha attacks, put a +1/+1 counter on it.
//	Raid — At the beginning of your end step, if you attacked this turn,
//	return target creature card with mana value less than or equal to
//	Alesha's power from your graveyard to the battlefield.
//
// The exporter drops the "mana value less than or equal to Alesha's
// power" bound from the Raid trigger's target, so it returned Witch-king
// of Angmar (MV 5) with Alesha at power 4 (tape r7 g602 #1195-1199), and
// it went on the stack with no legal target at all when the graveyard had
// no small enough creature (tape r5 g402 #197-200, CR 603.3d). The attack
// trigger stays AST-driven; this owns the Raid trigger.
func init() {
	registerAleshaWhoLaughsAtFate(Global())
	AddResetHook(registerAleshaWhoLaughsAtFate)
}

func registerAleshaWhoLaughsAtFate(r *Registry) {
	r.OnTriggerIf("Alesha, Who Laughs at Fate", "end_step", aleshaRaid, aleshaRaidTriggers)
}

// aleshaRaidTarget: the best creature card in its controller's graveyard
// with mana value at most Alesha's power (highest mana value).
func aleshaRaidTarget(gs *gameengine.GameState, perm *gameengine.Permanent) *gameengine.Card {
	power := gs.PowerOf(perm)
	var best *gameengine.Card
	for _, c := range gs.Seats[perm.Controller].Graveyard {
		if c == nil || !cardHasType(c, "creature") || !gameengine.CardCanEnterBattlefield(c) {
			continue
		}
		mv := c.EffectiveCMC()
		if mv > power {
			continue
		}
		if best == nil || mv > best.EffectiveCMC() {
			best = c
		}
	}
	return best
}

// aleshaRaidTriggers: your end step, you attacked this turn (intervening
// if, CR 603.4), and there is a legal target (CR 603.3d).
func aleshaRaidTriggers(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) bool {
	if gs == nil || perm == nil {
		return false
	}
	if active, ok := ctx["active_seat"].(int); !ok || active != perm.Controller {
		return false
	}
	return gameengine.CheckRaid(gs, perm.Controller) && aleshaRaidTarget(gs, perm) != nil
}

func aleshaRaid(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "alesha_raid_reanimate"
	if gs == nil || perm == nil || !gameengine.CheckRaid(gs, perm.Controller) {
		return
	}
	target := aleshaRaidTarget(gs, perm)
	if target == nil {
		return
	}
	if gameengine.ReanimateCardUnderControl(gs, target, perm.Controller, perm.Controller, false, "Alesha, Who Laughs at Fate") {
		emit(gs, slug, "Alesha, Who Laughs at Fate", map[string]interface{}{
			"seat":     perm.Controller,
			"returned": target.DisplayName(),
			"power":    gs.PowerOf(perm),
		})
	}
}
