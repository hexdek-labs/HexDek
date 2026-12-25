package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// trigger_actor_qualifiers.go — the qualifiers of a structured trigger
// actor ("a legendary creature YOU CONTROL WITH MANA VALUE 4 OR GREATER
// enters", "a creature TOKEN leaves the battlefield", "a NONTOKEN creature
// dies").
//
// observerETBMatches and observerTriggerMatches checked the actor's base
// type and read the controller restriction from Filter.Quantifier, which
// the exporter sets to "one"; they never read YouControl,
// OpponentControls, NonToken, Extra or the mana-value bound. Tape r4:
// Faramir, Steward of Gondor ("Whenever a legendary creature you control
// with mana value 4 or greater enters, you become the monarch") made its
// controller monarch for its own ETB (MV 3), for Thalia's Lieutenant (not
// legendary) and fired on opponents' creatures; Twilight Drover
// ("Whenever a creature TOKEN leaves the battlefield") grew to 10/10 off
// nontoken creatures leaving.

// actorQualifiersAllow reports whether subject satisfies the actor's
// controller, token, supertype and mana-value qualifiers, relative to the
// observer whose ability is triggering.
func actorQualifiersAllow(actor *gameast.Filter, observer, subject *Permanent) bool {
	if actor == nil || subject == nil {
		return true
	}
	if observer != nil {
		if actor.YouControl && subject.Controller != observer.Controller {
			return false
		}
		if actor.OpponentControls && subject.Controller == observer.Controller {
			return false
		}
	}
	if actor.NonToken && subject.IsToken() {
		return false
	}
	for _, e := range actor.Extra {
		switch strings.ToLower(strings.TrimSpace(e)) {
		case "token":
			if !subject.IsToken() {
				return false
			}
		case "nontoken":
			if subject.IsToken() {
				return false
			}
		case "legendary":
			if subject.Card == nil || !cardHasType(subject.Card, "legendary") {
				return false
			}
		}
	}
	if actor.ManaValueOp != "" && actor.ManaValue != nil {
		mv := 0
		if subject.Card != nil {
			mv = manaCostOf(subject.Card)
		}
		if !compareIntTarget(mv, actor.ManaValueOp, *actor.ManaValue) {
			return false
		}
	}
	return true
}
