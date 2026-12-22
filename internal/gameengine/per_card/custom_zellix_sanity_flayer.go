package per_card

import (
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

func init() {
	registerZellixSanityFlayer(Global())
	AddResetHook(registerZellixSanityFlayer)
}

func registerZellixSanityFlayer(r *Registry) {
	r.OnTrigger("Zellix, Sanity Flayer", "cards_milled", zellixHiveMind)
}

func zellixHiveMind(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if perm == nil || perm.PhasedOut || gameengine.IsFaceDown(perm) || gs.HasLostAllAbilities(perm) {
		return
	}
	results, _ := ctx["results"].([]gameengine.MillResult)
	for _, result := range results {
		for _, card := range result.Cards {
			if !gameengine.CardHasTypeExact(card, "creature") {
				continue
			}
			gameengine.PushTriggeredAbility(gs, perm, &gameast.CreateToken{
				Count: *gameast.NumInt(1),
				PT:    &[2]int{1, 1},
				Types: []string{"creature", "horror"},
				Color: []string{"B"},
			})
			break
		}
	}
}
