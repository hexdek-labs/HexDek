package per_card

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerOliviaOpulentOutlaw wires Olivia, Opulent Outlaw.
//
// Oracle text:
//
//	Flying, lifelink
//	Whenever one or more outlaws you control deal combat damage to a
//	player, create a Treasure token. (Assassins, Mercenaries, Pirates,
//	Rogues, and Warlocks are outlaws.)
//	{3}, Sacrifice two Treasures: Put two +1/+1 counters on each
//	creature you control. Activate only as a sorcery.
//
// We wire the outlaw-combat treasure trigger; the activated sac-two-
// treasures-for-anthem is left as a parser gap (multi-resource activation).
//
// #1442: the trigger ran on combat_damage_player (once per creature that
// connected) and de-duplicated once per turn, so extra outlaws left empty
// triggers on the stack and a second combat made no Treasure. It now runs
// once per player dealt damage by outlaws, per combat damage step.
var oliviaOutlawTypes = []string{"assassin", "mercenary", "pirate", "rogue", "warlock"}

func registerOliviaOpulentOutlaw(r *Registry) {
	onMatchingCreaturesYouControlDealCombatDamageToAPlayer(r, "Olivia, Opulent Outlaw", oliviaIsOutlaw, oliviaOutlawDamage)
}

func oliviaOutlawDamage(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "olivia_outlaw_treasure"
	if gs == nil || perm == nil {
		return
	}
	gameengine.CreateTreasureToken(gs, perm.Controller)
	defender, _ := ctx["defender_seat"].(int)
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat":          perm.Controller,
		"defender_seat": defender,
	})
}

func oliviaIsOutlaw(_ *gameengine.GameState, p *gameengine.Permanent) bool {
	if p == nil || p.Card == nil {
		return false
	}
	typeLine := strings.ToLower(p.Card.TypeLine)
	for _, ot := range oliviaOutlawTypes {
		for _, t := range p.Card.Types {
			if strings.EqualFold(t, ot) {
				return true
			}
		}
		if strings.Contains(typeLine, ot) {
			return true
		}
	}
	return false
}
