package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerRiteOfTheRagingStorm wires Rite of the Raging Storm:
//
//	Creatures named Lightning Rager can't attack you or planeswalkers you
//	control.
//	At the beginning of each player's upkeep, that player creates a 5/1 red
//	Elemental creature token named Lightning Rager. It has trample, haste, and
//	"At the beginning of the end step, sacrifice this token."
//
// Not shared: the only card that gives each player a token with an attack
// restriction and an expiry.
func registerRiteOfTheRagingStorm(r *Registry) {
	r.OnTrigger("Rite of the Raging Storm", "upkeep_controller", func(gs *gameengine.GameState, p *gameengine.Permanent, ctx map[string]interface{}) {
		who, _ := ctx["active_seat"].(int)
		mintTokens(gs, who, 1, p, false, func() *gameengine.Card {
			return &gameengine.Card{Name: "Lightning Rager", BasePower: 5, BaseToughness: 1, Colors: []string{"R"},
				Types: []string{"token", "creature", "elemental", "trample", "haste"}}
		})
		for _, q := range gs.Seats[who].Battlefield {
			if q != nil && q.Card.DisplayName() == "Lightning Rager" && q.Flags["rager_set"] == 0 {
				q.Flags["rager_set"] = 1
				if who != p.Controller {
					q.Flags[gameengine.CantAttackSeatFlag(p.Controller)] = 1
				}
				sacrificeAtNextEndStep(gs, q, "Lightning Rager")
			}
		}
	})
}
