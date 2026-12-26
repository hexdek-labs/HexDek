package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerKardurDoomscourgeCustom adds Kardur's "attacking creature
// dies → drain each opponent" trigger that the auto-gen ETB stub
// gained-life-on-ETB-only handler omits.
//
// Oracle text:
//
//	When Kardur enters, until your next turn, creatures your opponents
//	control attack each combat if able and attack a player other than
//	you if able.
//	Whenever an attacking creature dies, each opponent loses 1 life
//	and you gain 1 life.
//
// The ETB rider is a dynamic attack requirement, not actual goad.
// The remaining combat-solver review is logged explicitly. The death drain is wired
// fully — fires on `creature_dies` when the dying creature was
// attacking (we check perm.Flags["attacking"] which the engine sets
// during DealCombatDamageStep).
func registerKardurDoomscourgeCustom(r *Registry) {
	r.OnETB("Kardur, Doomscourge", kardurETBGoadFlag)
	r.OnTrigger("Kardur, Doomscourge", "creature_dies", kardurAttackerDeathDrain)
}

func kardurETBGoadFlag(gs *gameengine.GameState, perm *gameengine.Permanent) {
	if gs == nil || perm == nil {
		return
	}
	gameengine.RegisterOpponentAttackRequirementUntilNextTurn(gs, perm.Controller)
	emit(gs, "kardur_etb_attack_requirement", perm.Card.DisplayName(), map[string]interface{}{"seat": perm.Controller})
	// Keep this unresolved marker until the global requirement solver and
	// duration after player departure have been checked. A passing basic
	// combat probe must not misrepresent this as complete rules coverage.
	emitPartial(gs, "kardur_attack_requirement_review", perm.Card.DisplayName(), "competing_global_attack_requirements_not_verified")
}

func kardurAttackerDeathDrain(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "kardur_attacker_death_drain"
	if gs == nil || perm == nil || ctx == nil {
		return
	}
	dying, _ := ctx["perm"].(*gameengine.Permanent)
	if dying == nil {
		return
	}
	// Only attacking creatures count.
	if dying.Flags == nil || dying.Flags["attacking"] != 1 {
		return
	}
	gameengine.GainLife(gs, perm.Controller, 1, perm.Card.DisplayName())
	drained := 0
	for _, oppSeat := range gs.Opponents(perm.Controller) {
		if oppSeat < 0 || oppSeat >= len(gs.Seats) || gs.Seats[oppSeat] == nil || gs.Seats[oppSeat].Lost {
			continue
		}
		gameengine.LoseLife(gs, oppSeat, 1, perm.Card.DisplayName())
		drained++
	}
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat":           perm.Controller,
		"opps_drained":   drained,
		"dying_creature": dying.Card.DisplayName(),
	})
}
