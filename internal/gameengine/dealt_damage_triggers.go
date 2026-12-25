package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

var reEventThatMany = regexp.MustCompile(`(?i)\b(twice |three times )?that many\b`)

// substituteEventThatMany rewrites a residual body's plain "that many" to
// the resolving trigger's event amount ("create that many 1/1 … tokens" on
// Hornet Nest, "put that many charge counters on this artifact" on Sun
// Droplet), so the literal-count residual parsers can execute it. Only the
// innermost resolving item's own event answers, and "twice that many" is
// left alone.
func substituteEventThatMany(gs *GameState, raw string) string {
	if gs == nil || len(gs.resolvingItems) == 0 || !strings.Contains(strings.ToLower(raw), "that many") {
		return raw
	}
	it := gs.resolvingItems[len(gs.resolvingItems)-1]
	if it == nil || !it.HasEventCtx || it.EventAmount <= 0 {
		return raw
	}
	n := strconv.Itoa(it.EventAmount)
	return reEventThatMany.ReplaceAllStringFunc(raw, func(m string) string {
		if sm := reEventThatMany.FindStringSubmatch(m); sm != nil && sm[1] != "" {
			return m
		}
		return n
	})
}

// dealt_damage_triggers.go — #1290 (remainder): "is dealt damage" and
// non-combat "deals damage" triggers.
//
//	Boros Reckoner   "Whenever this creature is dealt damage, it deals that
//	                  much damage to any target."
//	Hornet Nest      "Whenever this creature is dealt damage, create that
//	                  many 1/1 green Insect creature tokens …"
//	Pain for All     "Whenever enchanted creature is dealt damage, it deals
//	                  that much damage to each opponent."
//	Sun Droplet      "Whenever you're dealt damage, put that many charge
//	                  counters on this artifact."
//	Spirit Link      "Whenever enchanted creature deals damage, you gain
//	                  that much life."
//
// The only dispatcher for damage triggers was the combat dealer's own
// (fireCombatDamageTriggers), which skips every receiver ("is dealt")
// trigger and only sees the source's own abilities. So "is dealt damage"
// triggers never fired at all, "deals damage" triggers never fired for
// non-combat damage, and "enchanted / equipped creature deals damage"
// never fired. These dispatchers fire them once per damage event with the
// amount dealt (read back by "that much" / "that many") and the damaged
// creature as the event object.

// damageTriggerSubject is the trigger's subject: the text between
// "whenever"/"when" and the verb ("this creature", "enchanted creature",
// "a dragon you control", "you're"). ok=false for any other head shape.
func damageTriggerSubject(raw, verb string) (string, bool) {
	head := combatDamageTriggerHead(raw)
	for _, lead := range []string{"whenever ", "when "} {
		rest, ok := strings.CutPrefix(head, lead)
		if !ok {
			continue
		}
		j := strings.Index(rest, verb)
		if j <= 0 {
			return "", false
		}
		return strings.TrimSpace(rest[:j]), true
	}
	return "", false
}

// isSelfSubject: "this creature", "~", "~ panther" (a name with the
// card-name stand-in), "this artifact".
func isSelfSubject(s string) bool {
	return strings.HasPrefix(s, "this ") || s == "~" || (strings.HasPrefix(s, "~ ") && !strings.Contains(s, " or "))
}

// damageTriggerAbilities yields every triggered ability of p, including
// the ones wrapped in an ability word.
func damageTriggerAbilities(p *Permanent) []*gameast.Triggered {
	if p == nil || p.Card == nil || p.Card.AST == nil {
		return nil
	}
	var out []*gameast.Triggered
	for _, ab := range p.Card.AST.Abilities {
		t, ok := ab.(*gameast.Triggered)
		if !ok {
			t = unwrapAbilityWordTriggered(ab)
		}
		if t != nil && t.Effect != nil {
			out = append(out, t)
		}
	}
	return out
}

// receiverTriggerEvent: the trigger is an "is dealt damage" one. combatOnly
// is set for "is dealt combat damage".
func receiverTriggerEvent(t *gameast.Triggered) (ok, combatOnly bool) {
	ev := strings.ToLower(strings.TrimSpace(t.Trigger.Event))
	switch ev {
	case "dealt_damage", "you_dealt_damage", "dealt_combat_damage":
	default:
		return false, false
	}
	head := combatDamageTriggerHead(t.Raw)
	return true, ev == "dealt_combat_damage" || strings.Contains(head, "dealt combat damage")
}

// damageTriggerHeadUnsupported: qualifiers this dispatcher does not model
// ("by a red instant", "for the first time each turn", "this turn").
func damageTriggerHeadUnsupported(head string) bool {
	return strings.Contains(head, " by ") || strings.Contains(head, "first time") ||
		strings.Contains(head, "this turn") || strings.Contains(head, " during ")
}

// firePermanentDealtDamageTriggers fires "<subject> is dealt [combat]
// damage" triggers for amount damage just dealt to recipient.
func firePermanentDealtDamageTriggers(gs *GameState, dealer, recipient *Permanent, amount int, combat bool) {
	if gs == nil || recipient == nil || recipient.Card == nil || amount <= 0 {
		return
	}
	for seatIdx, seat := range gs.Seats {
		if seat == nil {
			continue
		}
		bearers := append([]*Permanent(nil), seat.Battlefield...)
		for _, bearer := range bearers {
			for _, t := range damageTriggerAbilities(bearer) {
				ok, combatOnly := receiverTriggerEvent(t)
				if !ok || (combatOnly && !combat) {
					continue
				}
				if damageTriggerHeadUnsupported(combatDamageTriggerHead(t.Raw)) {
					continue
				}
				subj, ok := damageTriggerSubject(t.Raw, " is dealt ")
				if !ok {
					continue
				}
				if !dealtSubjectMatches(gs, subj, seatIdx, bearer, recipient) {
					continue
				}
				pushDamageTrigger(gs, bearer, t, recipient.Controller, amount, recipient, dealer, "is_dealt_damage")
			}
		}
	}
	// Bearer-recipient's own permanent may have left the battlefield
	// (lethal damage is checked later by SBA, so it is normally still
	// here); nothing further to do.
}

func dealtSubjectMatches(gs *GameState, subj string, seatIdx int, bearer, recipient *Permanent) bool {
	switch {
	case isSelfSubject(subj):
		return bearer == recipient
	case subj == "a creature you control":
		return seatIdx == recipient.Controller && gs.IsCreatureOf(recipient)
	case subj == "a permanent you control":
		return seatIdx == recipient.Controller
	}
	spec := classifyTriggerActor(subj)
	switch spec.class {
	case atkAttached:
		return bearer.AttachedTo == recipient
	case atkAllyYouControl:
		return seatIdx == recipient.Controller && spec.matchesAttacker(gs, recipient)
	case atkAnyCreature:
		return spec.matchesAttacker(gs, recipient)
	}
	return false
}

// firePlayerDealtDamageTriggers fires "whenever you're dealt [combat]
// damage" / "whenever an opponent is dealt damage" for amount damage just
// dealt to player seat.
func firePlayerDealtDamageTriggers(gs *GameState, dealer *Permanent, seat, amount int, combat bool) {
	if gs == nil || seat < 0 || seat >= len(gs.Seats) || amount <= 0 {
		return
	}
	for seatIdx, s := range gs.Seats {
		if s == nil {
			continue
		}
		bearers := append([]*Permanent(nil), s.Battlefield...)
		for _, bearer := range bearers {
			for _, t := range damageTriggerAbilities(bearer) {
				ok, combatOnly := receiverTriggerEvent(t)
				if !ok || (combatOnly && !combat) {
					continue
				}
				head := combatDamageTriggerHead(t.Raw)
				if damageTriggerHeadUnsupported(head) {
					continue
				}
				var match bool
				switch {
				case strings.HasPrefix(head, "whenever you're dealt "), strings.HasPrefix(head, "whenever you are dealt "):
					match = seat == seatIdx
				case strings.HasPrefix(head, "whenever an opponent is dealt "):
					match = seat != seatIdx
				}
				if !match {
					continue
				}
				pushDamageTrigger(gs, bearer, t, seat, amount, nil, dealer, "player_dealt_damage")
			}
		}
	}
}

// fireNoncombatDealerTriggers fires the dealer-side "deals damage"
// triggers for NON-combat damage (combat damage has its own dispatcher):
// the source's own "whenever this creature deals damage [to a creature /
// player]" and its attachments' "whenever enchanted / equipped creature
// deals damage".
func fireNoncombatDealerTriggers(gs *GameState, src *Permanent, amount int, targetKind string, targetSeat int, targetPerm *Permanent) {
	if gs == nil || src == nil || src.Card == nil || amount <= 0 {
		return
	}
	if !permanentOnBattlefield(gs, src) {
		// A spell, or a stand-in for one: no "this creature" to trigger.
		return
	}
	ctxSeat := -1
	if targetKind == "player" {
		ctxSeat = targetSeat
	}
	for _, t := range damageTriggerAbilities(src) {
		if !dealerTriggerEvent(t) {
			continue
		}
		subj, ok := damageTriggerSubject(t.Raw, " deals ")
		if !ok || !isSelfSubject(subj) {
			continue
		}
		if !combatDamageTriggerScopeOK(t, targetKind, targetPerm) {
			continue
		}
		pushDamageTrigger(gs, src, t, ctxSeat, amount, targetPerm, src, "deals_noncombat_damage")
	}
	fireAttachedDealerTriggers(gs, src, amount, targetKind, ctxSeat, targetPerm, false)
}

// fireAttachedDealerTriggers: "whenever enchanted / equipped creature
// deals damage" on src's attachments. In combat only the plain "deals
// damage" wording is handled here — "deals combat damage" attachments
// already fire from fireCombatDamageObserverTriggers.
func fireAttachedDealerTriggers(gs *GameState, src *Permanent, amount int, targetKind string, ctxSeat int, targetPerm *Permanent, combat bool) {
	for _, seat := range gs.Seats {
		if seat == nil {
			continue
		}
		bearers := append([]*Permanent(nil), seat.Battlefield...)
		for _, bearer := range bearers {
			if bearer == nil || bearer == src || bearer.AttachedTo != src {
				continue
			}
			for _, t := range damageTriggerAbilities(bearer) {
				if !dealerTriggerEvent(t) {
					continue
				}
				subj, ok := damageTriggerSubject(t.Raw, " deals ")
				if !ok || classifyTriggerActor(subj).class != atkAttached {
					continue
				}
				if !combatDamageTriggerScopeOK(t, targetKind, targetPerm) {
					continue
				}
				pushDamageTrigger(gs, bearer, t, ctxSeat, amount, src, src, "attached_deals_damage")
			}
		}
	}
}

// dealerTriggerEvent: a plain (not combat-only) "deals damage" trigger.
func dealerTriggerEvent(t *gameast.Triggered) bool {
	if ok, _ := receiverTriggerEvent(t); ok {
		return false
	}
	if !EventEquals(t.Trigger.Event, "deals_damage") || EventEquals(t.Trigger.Event, "deals_combat_damage") {
		return false
	}
	head := combatDamageTriggerHead(t.Raw)
	return !strings.Contains(head, "combat damage") && !damageTriggerHeadUnsupported(head) &&
		!strings.Contains(head, " deals noncombat damage") && !strings.Contains(head, " or more damage")
}

// damageEffectRecipientUnresolvable: the trigger deals damage to a
// recipient the exported filter cannot name — "any target that isn't a
// dragon" (base "that", which resolves to the damaged dragon itself, so
// Wrathful Red Dragon looped on its own damage), "that creature's
// controller" (Repercussion), "its controller" (Spiteful Shadows), "any
// other target" (Screaming Nemesis). Those stay undispatched, as before,
// rather than hit the wrong object.
func damageEffectRecipientUnresolvable(eff gameast.Effect) bool {
	switch e := eff.(type) {
	case *gameast.Damage:
		switch e.Target.Base {
		case "that", "its", "other":
			return true
		}
	case *gameast.Sequence:
		for _, it := range e.Items {
			if damageEffectRecipientUnresolvable(it) {
				return true
			}
		}
	case *gameast.Choice:
		for _, it := range e.Options {
			if damageEffectRecipientUnresolvable(it) {
				return true
			}
		}
	case *gameast.Optional_:
		return damageEffectRecipientUnresolvable(e.Body)
	case *gameast.Conditional:
		return damageEffectRecipientUnresolvable(e.Body) || damageEffectRecipientUnresolvable(e.ElseBody)
	}
	return false
}

func pushDamageTrigger(gs *GameState, bearer *Permanent, t *gameast.Triggered, ctxSeat, amount int, eventPerm, dealer *Permanent, kind string) {
	if bearer.Card != nil && PerCardOwnsTrigger(bearer.Card.DisplayName(), "damage_taken", "damaged", "creature_dealt_damage") {
		return
	}
	if damageEffectRecipientUnresolvable(t.Effect) {
		return
	}
	// "... deals damage to an opponent" means an opponent of the
	// trigger's controller (tape r8 g702: Curiosity's controller drew when
	// the creature it enchanted damaged that same player).
	if ctxSeat >= 0 && ctxSeat == bearer.Controller && strings.Contains(combatDamageTriggerHead(t.Raw), " to an opponent") {
		return
	}
	// A receiver trigger whose own resolution damaged its own bearer
	// (Boros Reckoner pointed at itself) is not re-dispatched: without a
	// player to stop it, that feedback never terminates.
	if kind == "is_dealt_damage" && dealer == bearer && eventPerm == bearer && resolvingSourceIs(gs, bearer) {
		return
	}
	details := map[string]interface{}{"event": kind}
	if eventPerm != nil && eventPerm.Card != nil {
		details["event_card"] = eventPerm.Card.DisplayName()
	}
	if dealer != nil && dealer.Card != nil {
		details["damage_source"] = dealer.Card.DisplayName()
	}
	gs.LogEvent(Event{
		Kind: "trigger_fires", Seat: bearer.Controller, Source: bearer.Card.DisplayName(),
		Amount: amount, Target: ctxSeat, Details: details,
	})
	withTriggerEventPerm(gs, ctxSeat, amount, eventPerm, func() {
		PushTriggeredAbilityNode(gs, bearer, t)
	})
}

// resolvingSourceIs: the innermost resolving item's source is p.
func resolvingSourceIs(gs *GameState, p *Permanent) bool {
	if gs == nil || len(gs.resolvingItems) == 0 {
		return false
	}
	it := gs.resolvingItems[len(gs.resolvingItems)-1]
	return it != nil && it.Source == p
}
