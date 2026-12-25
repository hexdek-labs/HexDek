package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerGrimHireling wires Grim Hireling.
//
// Oracle text (prod ast_dataset.jsonl):
//
//	Whenever one or more creatures you control deal combat damage to a
//	player, create two Treasure tokens.
//	{B}, Sacrifice X Treasures: Target creature gets -X/-X until end of
//	turn. Activate only as a sorcery.
//
// The trigger is queued once per player dealt combat damage in a step
// (group_combat_damage.go). It used to run per creature that connected
// and make one Treasure each, from "create that many" text that isn't on
// the card.
func registerGrimHireling(r *Registry) {
	onCreaturesYouControlDealCombatDamageToAPlayer(r, "Grim Hireling", grimHirelingCombatDamage)
	r.OnActivated("Grim Hireling", grimHirelingActivate)
}

func grimHirelingCombatDamage(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "grim_hireling_combat_treasure"
	if gs == nil || perm == nil || perm.Card == nil || ctx == nil {
		return
	}
	sourceSeat, _ := ctx["source_seat"].(int)
	if sourceSeat != perm.Controller {
		return
	}
	amount, _ := ctx["amount"].(int)
	if amount <= 0 {
		return
	}

	gameengine.CreateTreasureToken(gs, perm.Controller)
	gameengine.CreateTreasureToken(gs, perm.Controller)
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat":          perm.Controller,
		"treasure_made": 2,
		"damage":        amount,
	})
}

func grimHirelingActivate(gs *gameengine.GameState, src *gameengine.Permanent, abilityIdx int, ctx map[string]interface{}) {
	const slug = "grim_hireling_deathtouch_lifelink"
	if gs == nil || src == nil || src.Card == nil {
		return
	}
	emitPartial(gs, slug, src.Card.DisplayName(),
		"deathtouch_lifelink_grant_until_eot_not_yet_wired")
}
