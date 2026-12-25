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
//   - The Dragon Spirit is minted through CreateDoubledTokens +
//     CreateCreatureToken, so token doublers, InstanceID minting and
//     token_created triggers see it (#1468).
//   - The {1}{R} haste grant is the AST's (grant_ability, all creatures
//     you control, until end of turn). The OnActivated stub that logged
//     it as an unmodeled partial is gone (#1468).
func registerGoroGoroAndSatoru(r *Registry) {
	onMatchingCreaturesYouControlDealCombatDamageToAPlayer(r, "Goro-Goro and Satoru", goroGoroEnteredThisTurn, goroGoroCombatDamage)
}

func goroGoroEnteredThisTurn(_ *gameengine.GameState, src *gameengine.Permanent) bool {
	return src != nil && src.SummoningSick
}

func goroGoroCombatDamage(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "goro_goro_dragon_token"
	if gs == nil || perm == nil {
		return
	}
	seat := perm.Controller
	gameengine.CreateDoubledTokens(gs, seat, 1, perm, func() *gameengine.Permanent {
		tok := gameengine.CreateCreatureToken(gs, seat, "Dragon Spirit Token",
			[]string{"creature", "dragon", "spirit", "flying"}, 5, 5)
		if tok != nil {
			tok.Card.Colors = []string{"R"}
			tok.Card.TypeLine = "Token Creature — Dragon Spirit"
		}
		return tok
	})

	defender, _ := ctx["defender_seat"].(int)
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat":          perm.Controller,
		"defender_seat": defender,
	})
}
