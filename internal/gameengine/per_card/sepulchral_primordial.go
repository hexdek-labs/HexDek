package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Sepulchral Primordial — {5}{B}{B} Creature — Avatar 5/4, intimidate.
//
//	When this creature enters, for each opponent, you may put up to one
//	target creature card from that player's graveyard onto the battlefield
//	under your control.
//
// The ETB exports as Conditional{for_each "opponent", optional_effect
// "... from that player's graveyard ..."}. The generic for_each arm
// (for_each_iteration_r179.go) deliberately refuses bodies that refer to
// the iterated player, so the trigger logged condition_unrecognized and
// returned nothing (tape r17 g1604 #1045-#1050, with Bone Miser and Temmet
// in S1's graveyard). Here each opponent's graveyard gives up its best
// creature card (highest mana value, then power); the "may" is always
// taken, since the creature enters under your control.

const sepulchralPrimordialName = "Sepulchral Primordial"

func init() {
	registerSepulchralPrimordial(Global())
	AddResetHook(registerSepulchralPrimordial)
}

func registerSepulchralPrimordial(r *Registry) {
	r.OnETB(sepulchralPrimordialName, sepulchralPrimordialETB)
	r.OwnsETBTrigger(sepulchralPrimordialName)
}

func sepulchralPrimordialETB(gs *gameengine.GameState, perm *gameengine.Permanent) {
	if gs == nil || perm == nil || perm.Card == nil {
		return
	}
	var returned []string
	for _, opp := range gs.Opponents(perm.Controller) {
		s := gs.Seats[opp]
		if s == nil || s.Lost {
			continue
		}
		var best *gameengine.Card
		for _, c := range s.Graveyard {
			if c == nil || !cardHasType(c, "creature") {
				continue
			}
			if best == nil || cardCMC(c) > cardCMC(best) ||
				(cardCMC(c) == cardCMC(best) && c.BasePower > best.BasePower) {
				best = c
			}
		}
		if best == nil {
			continue
		}
		if p := enterBattlefieldWithETB(gs, perm.Controller, best, false); p != nil {
			returned = append(returned, best.DisplayName())
		}
	}
	emit(gs, "sepulchral_primordial_etb", sepulchralPrimordialName, map[string]interface{}{
		"seat": perm.Controller, "returned": returned,
	})
}
