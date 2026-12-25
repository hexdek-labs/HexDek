package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// leave_graveyard_triggers.go — "Whenever one or more cards leave your
// graveyard, ..." (Tormod, the Desecrator; Ark of Hunger; Spirit Mascot;
// Fuming Effigy; Teval, the Balanced Scale; Quintorius; ...).
//
// The exporter files these under the one_or_more_typed_event bucket, which
// no dispatcher reads, so the AST trigger never fired; Tormod's per_card
// handler fired once per card instead (#1399: Varina exiling two cards
// made two Zombies).
//
// "One or more" triggers once for a group of cards leaving together
// (CR 603.2c: one event, one trigger). The trigger is held for the next
// time a player would receive priority (CR 603.3) and is not added again
// while one from the same source is still waiting, so cards leaving
// during one cost payment or one resolution trigger it once.

var leaveGraveyardTriggerRE = regexp.MustCompile(`^whenever one or more (creature |artifact and/or creature )?cards leave your graveyard( during your turn)?$`)

// leaveGraveyardTrigger is a recognised "one or more [creature] cards
// leave your graveyard [during your turn]" trigger.
type leaveGraveyardTrigger struct {
	yourTurnOnly bool
	cardOK       func(*Card) bool
}

// The exporter files these under event buckets no dispatcher reads.
var leaveGraveyardEvents = map[string]bool{
	"one_or_more_typed_event":  true,
	"creature_cards_leave_gy":  true,
	"compound_card_zone_event": true,
}

func parseLeaveGraveyardTrigger(t *gameast.Triggered) (leaveGraveyardTrigger, bool) {
	if t == nil || !leaveGraveyardEvents[strings.ToLower(t.Trigger.Event)] {
		return leaveGraveyardTrigger{}, false
	}
	m := leaveGraveyardTriggerRE.FindStringSubmatch(combatDamageTriggerHead(t.Raw))
	if m == nil {
		return leaveGraveyardTrigger{}, false
	}
	spec := leaveGraveyardTrigger{yourTurnOnly: m[2] != "", cardOK: func(*Card) bool { return true }}
	switch strings.TrimSpace(m[1]) {
	case "creature":
		spec.cardOK = func(c *Card) bool { return CardHasTypeExact(c, "creature") }
	case "artifact and/or creature":
		spec.cardOK = func(c *Card) bool { return CardHasTypeExact(c, "creature") || CardHasTypeExact(c, "artifact") }
	}
	return spec, true
}

// fireLeaveGraveyardTriggers runs after card left ownerSeat's graveyard.
func fireLeaveGraveyardTriggers(gs *GameState, ownerSeat int, card *Card) {
	if gs == nil || card == nil || ownerSeat < 0 || ownerSeat >= len(gs.Seats) || gs.Seats[ownerSeat] == nil {
		return
	}
	seat := gs.Seats[ownerSeat]
	for _, bearer := range append([]*Permanent(nil), seat.Battlefield...) {
		if bearer == nil || bearer.Card == nil || bearer.Card.AST == nil || bearer.PhasedOut || bearer.Controller != ownerSeat {
			continue
		}
		if gs.HasLostAllAbilities(bearer) {
			continue
		}
		if HasTriggerHook != nil && PerCardOwnsTrigger(bearer.Card.DisplayName(), "graveyard_leave") {
			continue
		}
		for _, ab := range bearer.Card.AST.Abilities {
			t, ok := ab.(*gameast.Triggered)
			if !ok || t.Effect == nil {
				continue
			}
			spec, match := parseLeaveGraveyardTrigger(t)
			if !match || (spec.yourTurnOnly && gs.Active != ownerSeat) || !spec.cardOK(card) {
				continue
			}
			holdTriggerOnce(gs, bearer, func(item *StackItem) bool { return item.Trigger == t }, func() {
				PushTriggeredAbilityNode(gs, bearer, t)
			})
		}
	}
}

// QueueGroupedPerCardTrigger queues a per_card trigger for a "one or more
// ..." event: it waits for the next priority (CR 603.3) and is not queued
// again while one from perm with the same key is still waiting.
func QueueGroupedPerCardTrigger(gs *GameState, perm *Permanent, key string, handler func(*GameState, *Permanent, map[string]interface{}), ctx map[string]interface{}) {
	if gs == nil || perm == nil || handler == nil {
		return
	}
	holdTriggerOnce(gs, perm, func(item *StackItem) bool {
		k, _ := item.CostMeta["grouped_trigger_key"].(string)
		return k == key
	}, func() {
		before := len(gs.pendingTriggers)
		QueuePerCardTrigger(gs, perm, handler, ctx)
		for _, item := range gs.pendingTriggers[before:] {
			if item.Source == perm && item.CostMeta != nil {
				item.CostMeta["grouped_trigger_key"] = key
			}
		}
	})
}

// holdTriggerOnce collects the trigger push() adds into
// gs.heldGroupTriggers, unless one from src matching same is already
// waiting there. Held triggers join the pending queue the next time a
// player would receive priority, or at the next step.
func holdTriggerOnce(gs *GameState, src *Permanent, same func(*StackItem) bool, push func()) {
	for _, item := range gs.heldGroupTriggers {
		if item != nil && item.Source == src && same(item) {
			return
		}
	}
	BeginTriggerBatch(gs)
	before := len(gs.pendingTriggers)
	push()
	if len(gs.pendingTriggers) > before {
		gs.heldGroupTriggers = append(gs.heldGroupTriggers, gs.pendingTriggers[before:]...)
		gs.pendingTriggers = gs.pendingTriggers[:before]
	}
	gs.triggerBatchDepth--
}

// releaseHeldGroupTriggers moves held "one or more" triggers into the
// pending queue. A trigger whose controller has left the game ceases to
// exist (CR 800.4a).
func releaseHeldGroupTriggers(gs *GameState) {
	if gs == nil || len(gs.heldGroupTriggers) == 0 {
		return
	}
	held := gs.heldGroupTriggers
	gs.heldGroupTriggers = nil
	for _, item := range held {
		if item == nil || item.Controller < 0 || item.Controller >= len(gs.Seats) {
			continue
		}
		if s := gs.Seats[item.Controller]; s == nil || s.Lost || s.LeftGame {
			continue
		}
		gs.pendingTriggers = append(gs.pendingTriggers, item)
	}
}
