package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// norin_the_wary.go — #1322.
//
// Oracle text (Legendary Creature — Human Warrior, {R}, 2/1):
//
//	When a player casts a spell or a creature attacks, exile Norin. Return
//	it to the battlefield under its owner's control at the beginning of the
//	next end step.
//
// The exporter leaves this as a <long-tail:norin_the_wary> custom static
// with no handler, so Norin was never exiled (tape g101 #54/#66). Any
// spell cast and any declared attacker exile it; the canonical delayed
// flicker return brings it back at the next end step as a new object.
func init() {
	registerNorinTheWary(Global())
	AddResetHook(registerNorinTheWary)
}

func registerNorinTheWary(r *Registry) {
	if r == nil {
		return
	}
	r.OnTrigger("Norin the Wary", "spell_cast", norinExileAndReturn)
	r.OnTrigger("Norin the Wary", "creature_attacks", norinExileAndReturn)
}

func norinExileAndReturn(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "norin_the_wary_exile"
	if gs == nil || perm == nil || perm.Card == nil {
		return
	}
	// A second trigger in the same event finds Norin already gone.
	if !gameengine.IsEffectivelyOnBattlefield(gs, perm) {
		return
	}
	card := perm.Card
	owner := card.Owner
	if !gameengine.ExilePermanent(gs, perm, perm) {
		return
	}
	gameengine.RegisterDelayedFlickerReturn(gs, card, owner, false, card.DisplayName())
	emit(gs, slug, card.DisplayName(), map[string]interface{}{"owner": owner})
}
