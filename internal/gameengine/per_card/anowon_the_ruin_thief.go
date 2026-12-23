package per_card

import (
	"slices"
	"strings"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerAnowonTheRuinThief wires Anowon, the Ruin Thief.
//
// Oracle text (Scryfall, verified 2026-05-02):
//
//	Other Rogues you control get +1/+1.
//	Whenever one or more Rogues you control deal combat damage to a player,
//	that player mills cards equal to the damage dealt. If a creature card
//	is milled this way, you draw a card.
//
// Implementation:
//   - OnETB: emitPartial for the lord effect (+1/+1 to other Rogues).
//     Static P/T buff applied via applyTribalBuff for the existing Rogues
//     on the battlefield at ETB time. Rogues entering after ETB are not
//     retroactively buffed (static continuous layer not fully modeled).
//   - Collect one trigger per player damaged by one or more Rogues in
//     a combat damage step.
func registerAnowonTheRuinThief(r *Registry) {
	r.OnETB("Anowon, the Ruin Thief", anowonTheRuinThiefETB)
	r.OnTriggerCollector("Anowon, the Ruin Thief", "combat_damage_players_step", anowonTheRuinThiefCollectCombatDamage)
}

func anowonTheRuinThiefETB(gs *gameengine.GameState, perm *gameengine.Permanent) {
	const slug = "anowon_ruin_thief_lord"
	if gs == nil || perm == nil {
		return
	}
	// "Other Rogues you control get +1/+1." Registered as a §613 layer-7c
	// continuous effect so post-ETB Rogues are buffed dynamically and the
	// buff tears down when Anowon leaves.
	registerTribalLordStatic(gs, perm, "anowon_ruin_thief",
		otherTribePredicate(perm, "rogue"), 1, 1)
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat": perm.Controller, "layers": "7c +1/+1 other rogues",
	})
}

func anowonTheRuinThiefCollectCombatDamage(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	hits, _ := ctx["hits"].([]gameengine.CombatPlayerHit)
	damageByDefender := make(map[int]int)
	for _, hit := range hits {
		if hit.SourceSeat != perm.Controller {
			continue
		}
		if slices.ContainsFunc(hit.Subtypes, func(subtype string) bool {
			return strings.EqualFold(subtype, "rogue")
		}) {
			damageByDefender[hit.DefenderSeat] += hit.Amount
		}
	}
	// Iterate seats in turn order to give deterministic trigger collection.
	for _, defender := range gameengine.APNAPOrder(gs) {
		if amount := damageByDefender[defender]; amount > 0 {
			gameengine.QueuePerCardTrigger(gs, perm, anowonTheRuinThiefResolveMill, map[string]interface{}{
				"defender_seat": defender,
				"amount":        amount,
			})
		}
	}
}

func anowonTheRuinThiefResolveMill(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "anowon_ruin_thief_mill"
	defenderSeat := ctx["defender_seat"].(int)
	amount := ctx["amount"].(int)
	// Count the cards moved by one replacement-aware mill instruction.
	milled := 0
	creatureMilled := false
	for _, result := range gameengine.MillBatch(gs, []int{defenderSeat}, amount, perm) {
		milled += len(result.Cards)
		for _, card := range result.Cards {
			creatureMilled = creatureMilled || cardHasType(card, "creature")
		}
	}

	// Draw a card if any milled card was a creature.
	drew := false
	if creatureMilled && milled > 0 {
		drawn := drawOne(gs, perm.Controller, perm.Card.DisplayName())
		drew = drawn != nil
	}

	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat":            perm.Controller,
		"defender_seat":   defenderSeat,
		"damage":          amount,
		"milled":          milled,
		"creature_milled": creatureMilled,
		"drew":            drew,
	})
}
