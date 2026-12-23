package per_card

import (
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

func registerSidisiBroodTyrant(r *Registry) {
	r.OnETB("Sidisi, Brood Tyrant", sidisiETB)
	r.OnTrigger("Sidisi, Brood Tyrant", "creature_attacks", sidisiAttacks)
	r.OnTrigger("Sidisi, Brood Tyrant", "cards_milled", sidisiCardsMilled)
	r.OnTriggerCollector("Sidisi, Brood Tyrant", "zone_change", sidisiZoneChange)
}

func sidisiETB(gs *gameengine.GameState, perm *gameengine.Permanent) {
	sidisiMillThree(gs, perm, "etb")
}

func sidisiAttacks(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if attacker, _ := ctx["attacker_perm"].(*gameengine.Permanent); attacker == perm {
		sidisiMillThree(gs, perm, "attack")
	}
}

func sidisiMillThree(gs *gameengine.GameState, perm *gameengine.Permanent, source string) {
	if gs == nil || perm == nil {
		return
	}
	results := gameengine.MillBatch(gs, []int{perm.Controller}, 3, perm)
	creatures := 0
	for _, result := range results {
		for _, card := range result.Graveyard {
			if gameengine.CardHasTypeExact(card, "creature") {
				creatures++
			}
		}
	}
	emit(gs, "sidisi_brood_tyrant_mill_three", perm.Card.DisplayName(), map[string]interface{}{
		"seat":      perm.Controller,
		"trigger":   source,
		"creatures": creatures,
	})
}

func sidisiCardsMilled(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	results, _ := ctx["results"].([]gameengine.MillResult)
	for _, result := range results {
		if result.Seat != perm.Controller {
			continue
		}
		for _, card := range result.Graveyard {
			if gameengine.CardHasTypeExact(card, "creature") {
				sidisiQueueZombie(gs, perm, card)
				return
			}
		}
	}
}

func sidisiZoneChange(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	grouped, _ := ctx["grouped_mill"].(bool)
	seat, hasSeat := ctx["seat"].(int)
	card, _ := ctx["moved_card"].(*gameengine.Card)
	if grouped || !hasSeat || seat != perm.Controller ||
		ctx["from_zone"] != "library" || ctx["to_zone"] != "graveyard" ||
		card == nil || !gameengine.CardHasTypeExact(card, "creature") {
		return
	}
	sidisiQueueZombie(gs, perm, card)
}

func sidisiQueueZombie(gs *gameengine.GameState, perm *gameengine.Permanent, card *gameengine.Card) {
	if perm.PhasedOut || gameengine.IsFaceDown(perm) || gs.HasLostAllAbilities(perm) {
		return
	}
	gameengine.PushTriggeredAbility(gs, perm, &gameast.CreateToken{
		Count: *gameast.NumInt(1),
		PT:    &[2]int{2, 2},
		Types: []string{"creature", "zombie"},
		Color: []string{"B"},
	})
	emit(gs, "sidisi_creature_milled_token", perm.Card.DisplayName(), map[string]interface{}{
		"seat":   perm.Controller,
		"milled": card.DisplayName(),
	})
}
