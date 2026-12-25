package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerGoroGoroAndSatoru wires Goro-Goro and Satoru.
//
// Oracle text (Scryfall, verified 2026-05-04):
//
//	Whenever one or more creatures you control that entered this turn
//	  deal combat damage to a player, create a 5/5 red Dragon Spirit
//	  creature token with flying.
//	{1}{R}: Creatures you control gain haste until end of turn.
//
// Implementation:
//   - The trigger runs on the combat damage step event: once per player
//     dealt damage by creatures Goro-Goro's controller controls that
//     entered this turn, per step (#1442; it used to run per creature
//     that connected and de-duplicate once per turn, and it read a
//     "damage_seat" key the event never carried). "Entered this turn" is
//     read as summoning sickness: the engine has no per-permanent entry
//     turn, and during its controller's turn a creature is summoning sick
//     exactly when it came under that player's control this turn.
//   - Activated haste-grant uses the layers pipeline — emitPartial.
func registerGoroGoroAndSatoru(r *Registry) {
	onMatchingCreaturesYouControlDealCombatDamageToAPlayer(r, "Goro-Goro and Satoru", goroGoroEnteredThisTurn, goroGoroCombatDamage)
	r.OnActivated("Goro-Goro and Satoru", goroGoroHasteGrant)
}

func goroGoroEnteredThisTurn(_ *gameengine.GameState, src *gameengine.Permanent) bool {
	return src != nil && src.SummoningSick
}

func goroGoroCombatDamage(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "goro_goro_dragon_token"
	if gs == nil || perm == nil {
		return
	}
	token := &gameengine.Card{
		Name:          "Dragon Spirit Token",
		Owner:         perm.Controller,
		BasePower:     5,
		BaseToughness: 5,
		Types:         []string{"token", "creature", "dragon", "spirit", "kw:flying"},
		Colors:        []string{"R"},
		TypeLine:      "Token Creature — Dragon Spirit",
	}
	enterBattlefieldWithETB(gs, perm.Controller, token, false)

	defender, _ := ctx["defender_seat"].(int)
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat":          perm.Controller,
		"defender_seat": defender,
	})
}

func goroGoroHasteGrant(gs *gameengine.GameState, src *gameengine.Permanent, abilityIdx int, ctx map[string]interface{}) {
	if gs == nil || src == nil {
		return
	}
	emitPartial(gs, "goro_goro_haste_grant", src.Card.DisplayName(),
		"ueot_haste_grant_not_modeled_by_layers_pipeline")
}
