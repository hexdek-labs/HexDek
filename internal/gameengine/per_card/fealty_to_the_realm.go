package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Fealty to the Realm (tape r6 g506 #498)
//
// Oracle text:
//
//	Enchant creature
//	When this Aura enters, you become the monarch.
//	The monarch controls enchanted creature.
//	Enchanted creature attacks each combat if able and can't attack you.
//
// The card exports as a "<long-tail:fealty_to_the_realm>" placeholder, so
// its enters trigger never made anyone the monarch. The ETB handler does
// that. The control and attack clauses are not modelled (logged partial).

func init() {
	registerFealtyToTheRealm(Global())
	AddResetHook(registerFealtyToTheRealm)
}

func registerFealtyToTheRealm(r *Registry) {
	r.OnETB("Fealty to the Realm", fealtyToTheRealmETB)
}

func fealtyToTheRealmETB(gs *gameengine.GameState, perm *gameengine.Permanent) {
	if gs == nil || perm == nil || perm.Card == nil {
		return
	}
	gameengine.BecomeMonarch(gs, perm.Controller)
	emitPartial(gs, "fealty_to_the_realm", "Fealty to the Realm", "monarch_controls_enchanted_creature_and_attack_requirement_not_modeled")
	emit(gs, "fealty_to_the_realm", "Fealty to the Realm", map[string]interface{}{
		"seat":    perm.Controller,
		"monarch": true,
	})
}
