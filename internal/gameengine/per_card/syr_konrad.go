package per_card

import (
	"slices"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

func init() {
	gameengine.SnapshotCreatureDeathObserversHook = snapshotSyrKonradObservers
}

func snapshotSyrKonradObservers(gs *gameengine.GameState) gameengine.CreatureDeathObserver {
	var sources []*gameengine.Permanent
	name := normalizeName("Syr Konrad, the Grim")
	for _, seat := range gs.Seats {
		if seat == nil || seat.Lost || seat.LeftGame {
			continue
		}
		for _, perm := range seat.Battlefield {
			if perm != nil && perm.Card != nil &&
				slices.Contains(lookupCandidates(perm.Card.DisplayName()), name) &&
				syrKonradHasAbility(gs, perm) {
				sources = append(sources, perm)
			}
		}
	}
	if len(sources) == 0 {
		return func(*gameengine.GameState, *gameengine.Permanent) {}
	}
	return func(gs *gameengine.GameState, dying *gameengine.Permanent) {
		for _, source := range sources {
			if dying != source {
				syrKonradPushDamage(gs, source)
			}
		}
	}
}

func registerSyrKonrad(r *Registry) {
	r.OnTriggerCollector("Syr Konrad, the Grim", "creature_dies", syrKonradCreatureDies)
	r.OnTriggerCollector("Syr Konrad, the Grim", "zone_change", syrKonradCardEntersGraveyard)
	r.OnTriggerCollector("Syr Konrad, the Grim", "graveyard_leave", syrKonradCardLeavesGraveyard)
}

func syrKonradCreatureDies(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	lookback, _ := ctx["death_lookback"].(bool)
	dying, _ := ctx["perm"].(*gameengine.Permanent)
	if !lookback && dying != nil && dying != perm {
		syrKonradQueueDamage(gs, perm)
	}
}

func syrKonradCardEntersGraveyard(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if ctx["to_zone"] != "graveyard" || ctx["from_zone"] == "battlefield" {
		return
	}
	card, _ := ctx["card_data"].(*gameengine.Card)
	if card != nil && gameengine.CardHasTypeExact(card, "creature") {
		syrKonradQueueDamage(gs, perm)
	}
}

func syrKonradCardLeavesGraveyard(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	seat, hasSeat := ctx["seat"].(int)
	card, _ := ctx["card"].(*gameengine.Card)
	if hasSeat && seat == perm.Controller && card != nil && card != perm.Card &&
		ctx["to_zone"] != "graveyard" && gameengine.CardHasTypeExact(card, "creature") {
		syrKonradQueueDamage(gs, perm)
	}
}

func syrKonradHasAbility(gs *gameengine.GameState, perm *gameengine.Permanent) bool {
	return !perm.PhasedOut && !gameengine.IsFaceDown(perm) && !gs.HasLostAllAbilities(perm)
}

func syrKonradQueueDamage(gs *gameengine.GameState, perm *gameengine.Permanent) {
	if syrKonradHasAbility(gs, perm) {
		syrKonradPushDamage(gs, perm)
	}
}

func syrKonradPushDamage(gs *gameengine.GameState, perm *gameengine.Permanent) {
	gameengine.PushTriggeredAbility(gs, perm, &gameast.Damage{
		Amount: *gameast.NumInt(1),
		Target: gameast.Filter{Base: "opponent", Quantifier: "each"},
	})
}
