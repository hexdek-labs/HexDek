package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// combat_damage_trigger_scope.go — #1322 (Ohran Frostfang and the whole
// "deals combat damage to a player" family).
//
// Every combat-damage trigger event the parser emits (combat_damage_player,
// combat_damage_creature, combat_damage_opponent, self_combat_damage, …)
// aliases to the single engine event deals_combat_damage, so the dealer's
// own dispatch in fireCombatDamageTriggers fired all of them on every
// combat-damage instance: a "deals combat damage to a player" trigger fired
// when the creature was blocked and hit a creature, and a "deals combat
// damage to a creature" trigger fired on player damage. The scope is
// recovered from the trigger's text (the parser keeps the recipient there),
// falling back to the event name for placeholder raws.

type cdTriggerScope int

const (
	cdScopeAny cdTriggerScope = iota
	cdScopePlayer
	cdScopePlayerOrPlaneswalker
	cdScopePlayerOrBattle
	cdScopeCreature
	// cdScopeReceiver — "is dealt damage" / "you're dealt damage": a
	// receiving-side trigger, never the dealer's.
	cdScopeReceiver
)

// combatDamageTriggerHead is the trigger condition: the lowercased raw up
// to the first comma.
func combatDamageTriggerHead(raw string) string {
	h := strings.ToLower(strings.TrimSpace(raw))
	// The head ends at the first comma after "combat damage", so a comma
	// list in the actor ("one or more Mutants, Ninjas, and/or Turtles you
	// control deal combat damage to a player, ...") stays whole (#1468).
	from := 0
	if i := strings.Index(h, "combat damage"); i >= 0 {
		from = i
	}
	if i := strings.Index(h[from:], ","); i >= 0 {
		h = h[:from+i]
	}
	return strings.TrimSpace(h)
}

func combatDamageTriggerScope(t *gameast.Triggered) cdTriggerScope {
	head := combatDamageTriggerHead(t.Raw)
	if head != "" && !strings.HasPrefix(head, "<") {
		switch {
		case strings.Contains(head, " is dealt "), strings.Contains(head, " are dealt "),
			strings.Contains(head, "you're dealt "), strings.Contains(head, "you are dealt "):
			return cdScopeReceiver
		case strings.Contains(head, "damage to a player or planeswalker"):
			return cdScopePlayerOrPlaneswalker
		case strings.Contains(head, "damage to a player or battle"):
			return cdScopePlayerOrBattle
		case strings.Contains(head, "damage to a creature"):
			return cdScopeCreature
		case strings.Contains(head, "damage to a player"),
			strings.Contains(head, "damage to an opponent"),
			strings.Contains(head, "damage to one of your opponents"),
			strings.Contains(head, "damage to defending player"),
			strings.Contains(head, "damage to that player"),
			strings.Contains(head, "damage to one or more players"),
			strings.Contains(head, "damage to one or more of your opponents"),
			strings.HasSuffix(head, "damage to you"):
			return cdScopePlayer
		}
		return cdScopeAny
	}
	switch strings.ToLower(strings.TrimSpace(t.Trigger.Event)) {
	case "combat_damage_player", "creature_combat_damage_to_player", "self_deals_damage_player",
		"group_combat_damage_player", "combat_damage_opponent", "combat_damage_to_player":
		return cdScopePlayer
	case "combat_damage_player_or_pw":
		return cdScopePlayerOrPlaneswalker
	case "combat_damage_player_or_battle":
		return cdScopePlayerOrBattle
	case "combat_damage_creature":
		return cdScopeCreature
	case "dealt_damage", "you_dealt_damage", "dealt_combat_damage":
		return cdScopeReceiver
	}
	return cdScopeAny
}

// combatDamageTriggerScopeOK reports whether a combat-damage trigger
// matches this damage instance's recipient.
func combatDamageTriggerScopeOK(t *gameast.Triggered, targetKind string, targetPerm *Permanent) bool {
	switch combatDamageTriggerScope(t) {
	case cdScopePlayer:
		return targetKind == "player"
	case cdScopePlayerOrPlaneswalker:
		return targetKind == "player" || (targetPerm != nil && targetPerm.IsPlaneswalker())
	case cdScopePlayerOrBattle:
		return targetKind == "player" || (targetPerm != nil && targetPerm.IsBattle())
	case cdScopeCreature:
		return targetKind == "creature" && targetPerm != nil && targetPerm.IsCreature()
	case cdScopeReceiver:
		return false
	}
	return true
}

// combatDamageTriggerExcludesBearer: "whenever another creature you
// control deals combat damage …" does not fire for the bearer's own damage.
func combatDamageTriggerExcludesBearer(raw string) bool {
	return strings.HasPrefix(combatDamageTriggerHead(raw), "whenever another ")
}

// combatDamageTriggerActor extracts the single-object actor phrase of a
// combat-damage trigger ("a creature you control", "equipped creature").
// Group wordings ("one or more creatures you control deal …") use the
// plural verb and are not matched.
func combatDamageTriggerActor(head string) string {
	for _, lead := range []string{"whenever ", "when "} {
		rest, ok := strings.CutPrefix(head, lead)
		if !ok {
			continue
		}
		if j := strings.Index(rest, " deals combat damage"); j > 0 {
			return strings.TrimSpace(rest[:j])
		}
		return ""
	}
	return ""
}

// fireCombatDamageObserverTriggers dispatches combat-damage triggers whose
// actor is some OTHER object than the bearer: "a [filtered] creature you
// control" on the source controller's other permanents, and "equipped /
// enchanted creature" on the source's attachments. Cards with a per_card
// combat-damage handler are skipped (the handler is authoritative).
func fireCombatDamageObserverTriggers(gs *GameState, src *Permanent, amount int, targetKind string, targetSeat int, targetPerm *Permanent) {
	if gs == nil || src == nil || src.Card == nil {
		return
	}
	for seatIdx, seat := range gs.Seats {
		if seat == nil {
			continue
		}
		bearers := append([]*Permanent(nil), seat.Battlefield...)
		for _, bearer := range bearers {
			if bearer == nil || bearer == src || bearer.Card == nil || bearer.Card.AST == nil {
				continue
			}
			for _, ab := range bearer.Card.AST.Abilities {
				t, ok := ab.(*gameast.Triggered)
				if !ok {
					t = unwrapAbilityWordTriggered(ab)
				}
				if t == nil || t.Effect == nil || !EventEquals(t.Trigger.Event, "deals_combat_damage") {
					continue
				}
				actor := combatDamageTriggerActor(combatDamageTriggerHead(t.Raw))
				if actor == "" {
					continue
				}
				var spec attackTriggerSpec
				if actor == "a creature you control" {
					spec = attackTriggerSpec{class: atkAllyYouControl}
				} else {
					spec = classifyTriggerActor(actor)
				}
				switch spec.class {
				case atkAllyYouControl:
					if seatIdx != src.Controller || !spec.matchesAttacker(gs, src) {
						continue
					}
				case atkAttached:
					if bearer.AttachedTo != src {
						continue
					}
				default:
					continue
				}
				if !combatDamageTriggerScopeOK(t, targetKind, targetPerm) {
					continue
				}
				if HasTriggerHook != nil &&
					PerCardOwnsTrigger(bearer.Card.DisplayName(), "combat_damage_player", "combat_damage_players_step") {
					continue
				}
				gs.LogEvent(Event{
					Kind: "trigger_fires", Seat: bearer.Controller,
					Source: bearer.Card.DisplayName(), Amount: amount,
					Target: targetSeat,
					Details: map[string]interface{}{
						"event":           "deals_combat_damage_observer",
						"target_kind":     targetKind,
						"trigger_by_card": src.Card.DisplayName(),
						"rule":            "510.2",
					},
				})
				ctxSeat := -1
				if targetKind == "player" {
					ctxSeat = targetSeat
				}
				withTriggerEventPerm(gs, ctxSeat, amount, src, func() {
					PushTriggeredAbilityNode(gs, bearer, t)
				})
			}
		}
	}
}
