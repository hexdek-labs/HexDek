package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// group_combat_damage.go — per_card side of "Whenever one or more
// creatures ... deal combat damage to a player / to you".
//
// Handlers for these cards used to run on combat_damage_player, which
// fires once per creature that connected. Each one then de-duplicated per
// (defender, turn) itself, which left an empty extra trigger on the stack
// for every additional creature (Rev, Tithe Extractor in #1399) and
// skipped the trigger in a second combat the same turn. The step event
// combat_damage_players_step carries all of a combat damage step's player
// hits at once (CR 510.2: they are dealt simultaneously), so the trigger
// is queued once per player dealt damage, per step.

// groupCDHit is one player dealt combat damage this step, with the total.
type groupCDHit struct {
	defender int
	amount   int
	sources  []*gameengine.Permanent
}

// groupCombatDamageHits groups the step's hits that keep(hit) accepts by
// defending player, in APNAP order.
func groupCombatDamageHits(gs *gameengine.GameState, ctx map[string]interface{}, keep func(gameengine.CombatPlayerHit) bool) []groupCDHit {
	hits, _ := ctx["hits"].([]gameengine.CombatPlayerHit)
	byDefender := map[int]*groupCDHit{}
	for _, h := range hits {
		if h.Amount <= 0 || !keep(h) {
			continue
		}
		g := byDefender[h.DefenderSeat]
		if g == nil {
			g = &groupCDHit{defender: h.DefenderSeat}
			byDefender[h.DefenderSeat] = g
		}
		g.amount += h.Amount
		if h.Source != nil {
			g.sources = append(g.sources, h.Source)
		}
	}
	var out []groupCDHit
	for _, s := range gameengine.APNAPOrder(gs) {
		if g := byDefender[s]; g != nil {
			out = append(out, *g)
		}
	}
	return out
}

// onCreaturesYouControlDealCombatDamageToAPlayer registers resolve as
// "Whenever one or more creatures you control deal combat damage to a
// player": queued once per player dealt damage by creatures its
// controller controls, with source_seat, defender_seat and amount in ctx.
func onCreaturesYouControlDealCombatDamageToAPlayer(r *Registry, name string, resolve TriggerHandler) {
	onMatchingCreaturesYouControlDealCombatDamageToAPlayer(r, name, nil, resolve)
}

// onMatchingCreaturesYouControlDealCombatDamageToAPlayer is
// onCreaturesYouControlDealCombatDamageToAPlayer restricted to source
// creatures match accepts ("one or more outlaws you control", "... with
// power 7 or greater", "... that entered this turn"). amount in ctx is
// the damage those creatures dealt that player. A nil match accepts every
// creature.
func onMatchingCreaturesYouControlDealCombatDamageToAPlayer(r *Registry, name string, match func(gs *gameengine.GameState, src *gameengine.Permanent) bool, resolve TriggerHandler) {
	r.OnTriggerCollector(name, "combat_damage_players_step", func(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
		if gs == nil || perm == nil || ctx == nil {
			return
		}
		for _, g := range groupCombatDamageHits(gs, ctx, func(h gameengine.CombatPlayerHit) bool {
			if h.SourceSeat != perm.Controller {
				return false
			}
			return match == nil || (h.Source != nil && match(gs, h.Source))
		}) {
			gameengine.QueuePerCardTrigger(gs, perm, resolve, map[string]interface{}{
				"source_seat":   perm.Controller,
				"defender_seat": g.defender,
				"amount":        g.amount,
			})
		}
	})
}
