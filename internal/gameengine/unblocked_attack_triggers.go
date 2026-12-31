package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// unblocked_attack_triggers.go — "Whenever this creature attacks and isn't
// blocked, ..." (Ophidian, Abyssal Nightstalker, Crypt Cobra, Mindstab
// Thrull, Goblin Vandal + ~30), "Whenever enchanted creature attacks and
// isn't blocked" (Cloak of Confusion, Farrel's Mantle) and "Whenever a
// Rogue you control attacks and isn't blocked" (Stinkdrinker Bandit).
//
// CR 509.3g: such an ability triggers if no creatures are declared as
// blockers for that creature. The exporter files the event as
// attack_unblocked, which was an alias of "attack", so the ability
// triggered as attackers were declared, whether or not the creature was
// then blocked: Ophidian drew and dealt no damage, Abyssal Nightstalker
// made the defender discard, through every block. The alias is gone; the
// declare-blockers step fires these for each attacker left unblocked, with
// that attacker as the trigger's event object ("it", "defending player").

// reUnblockedActor captures the actor phrase of an "attacks and isn't
// blocked" trigger.
var reUnblockedActor = regexp.MustCompile(`^(?:whenever|when) (.+?) attacks(?: a player)? and isn['’]t blocked,`)

// unblockedTriggers returns the attack_unblocked triggered abilities of c.
func unblockedTriggers(c *Card) []*gameast.Triggered {
	if c == nil || c.AST == nil {
		return nil
	}
	var out []*gameast.Triggered
	for _, ab := range c.AST.Abilities {
		t, ok := ab.(*gameast.Triggered)
		if !ok {
			t = unwrapAbilityWordTriggered(ab)
		}
		if t != nil && t.Effect != nil && strings.EqualFold(strings.TrimSpace(t.Trigger.Event), "attack_unblocked") {
			out = append(out, t)
		}
	}
	return out
}

// unblockedTriggerMatches reports whether bearer's trigger is about atk.
func unblockedTriggerMatches(gs *GameState, bearer *Permanent, trig *gameast.Triggered, atk *Permanent) bool {
	m := reUnblockedActor.FindStringSubmatch(strings.ToLower(strings.TrimSpace(trig.Raw)))
	if m == nil {
		return false
	}
	actor := strings.TrimSpace(m[1])
	switch actor {
	case "this creature", "~", "this permanent", "this vehicle", strings.ToLower(bearer.Card.DisplayName()):
		return bearer == atk
	}
	spec := classifyTriggerActor(actor)
	switch spec.class {
	case atkAttached:
		return bearer.AttachedTo == atk
	case atkAllyYouControl:
		return bearer.Controller == atk.Controller && spec.matchesAttacker(gs, atk)
	case atkAnyCreature:
		return spec.matchesAttacker(gs, atk)
	}
	return false
}

// fireUnblockedAttackTriggers puts the "attacks and isn't blocked"
// triggers of every permanent on the stack for each attacker with no
// declared blockers (CR 509.3g).
func fireUnblockedAttackTriggers(gs *GameState, attackers []*Permanent, blockerMap map[*Permanent][]*Permanent) {
	if gs == nil {
		return
	}
	for _, atk := range attackers {
		if atk == nil || atk.Card == nil || len(blockerMap[atk]) > 0 || !atk.IsAttacking() || !alive(gs, atk) {
			continue
		}
		for _, s := range gs.Seats {
			if s == nil {
				continue
			}
			for _, bearer := range append([]*Permanent(nil), s.Battlefield...) {
				if bearer == nil || bearer.Card == nil || bearer.PhasedOut {
					continue
				}
				for _, trig := range unblockedTriggers(bearer.Card) {
					if !unblockedTriggerMatches(gs, bearer, trig, atk) {
						continue
					}
					gs.LogEvent(Event{
						Kind: "trigger_fires", Seat: bearer.Controller, Source: bearer.Card.DisplayName(),
						Details: map[string]interface{}{"event": "attack_unblocked", "attacker": atk.Card.DisplayName(), "rule": "509.3g"},
					})
					push := func() { PushTriggeredAbilityNode(gs, bearer, trig) }
					// "that player" is the defending player (Master of
					// Cruelties: "that player's life total becomes 1").
					if def, ok := AttackerDefender(atk); ok && def >= 0 && def < len(gs.Seats) {
						withTriggerEventPerm(gs, def, 0, atk, push)
					} else {
						withTriggerEventObject(gs, atk, push)
					}
					if gs.CheckEnd() {
						return
					}
				}
			}
		}
	}
}
