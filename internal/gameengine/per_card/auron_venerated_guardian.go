package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Auron, Venerated Guardian — Vigilance.
//
//	Shooting Star — Whenever Auron attacks, put a +1/+1 counter on it.
//	When you do, exile target creature defending player controls with
//	power less than Auron's power until Auron leaves the battlefield.
//
// The flavor-word prefix broke the export: the attack trigger is a
// parsed_tail Static ("shooting star - whenever ~ attacks, put a +1/+1
// counter on it") and the reflexive exile a when_you_do trigger nothing
// fires. Tape r17 g1601 #1825-#1829: no counter, no exile, and Auron dealt
// only its base 2. The attack trigger, its reflexive exile (the defending
// player's highest-power creature with power below Auron's, after the
// counter) and the return when Auron leaves are implemented here.

const auronName = "Auron, Venerated Guardian"

func init() {
	registerAuronVeneratedGuardian(Global())
	AddResetHook(registerAuronVeneratedGuardian)
}

func registerAuronVeneratedGuardian(r *Registry) {
	r.OnTriggerIf(auronName, "creature_attacks", auronAttacks, auronIsAttacker)
	r.OnTrigger(auronName, "permanent_ltb", ltbReturnLinkedExile)
}

func auronIsAttacker(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) bool {
	atk, _ := ctx["attacker_perm"].(*gameengine.Permanent)
	return perm != nil && atk == perm
}

func auronAttacks(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil || perm.Card == nil {
		return
	}
	if gameengine.PutCountersTriggered(gs, perm, "+1/+1", 1, perm) <= 0 {
		return // "When you do": no counter, no exile
	}
	def, ok := gameengine.AttackerDefender(perm)
	if !ok || def < 0 || def >= len(gs.Seats) || gs.Seats[def] == nil {
		return
	}
	power := gs.PowerOf(perm)
	var best *gameengine.Permanent
	for _, p := range gs.Seats[def].Battlefield {
		if p == nil || p.Card == nil || p.PhasedOut || !gs.IsCreatureOf(p) {
			continue
		}
		pw := gs.PowerOf(p)
		if pw >= power || !gameengine.CanBeTargetedBy(gs, p, perm.Controller) {
			continue
		}
		if best == nil || pw > gs.PowerOf(best) {
			best = p
		}
	}
	if best == nil {
		return
	}
	name := best.Card.DisplayName()
	exileLinkedPermanent(gs, perm, best)
	emit(gs, "auron_shooting_star", auronName, map[string]interface{}{
		"seat": perm.Controller, "exiled": name, "auron_power": power,
	})
}
