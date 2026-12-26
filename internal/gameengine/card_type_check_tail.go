package gameengine

import "strings"

// card_type_check_tail.go — "If it was a creature card, create a 1/1 white
// Human Soldier creature token" after "Exile target card from a graveyard"
// (General's Enforcer; tape r12 g1105 #332), Scavenging Ooze, and the other
// card_type_check tails (79 corpus rows).
//
// The tail is a separate if_intervening_tail Static after the ability.
// continuationEffects only carried typed_spell_effect sentences, so the
// rider never ran. It is now a continuation, decided against the object
// the ability just acted on (the effect chain's most recent object, by
// last-known information). With no such object the rider does nothing
// rather than assuming the condition holds.

// cardTypeCheckArg reads a card_type_check condition argument.
func cardTypeCheckArg(arg interface{}) (string, bool) {
	kind, args, ok := modShape(arg)
	if !ok || kind != "card_type_check" || len(args) < 1 {
		return "", false
	}
	s, _ := args[0].(string)
	s = strings.ToLower(strings.TrimSpace(s))
	return s, s != ""
}

// cardTypeCheckHolds evaluates a card_type_check spec against c.
func cardTypeCheckHolds(c *Card, spec string) (holds, decided bool) {
	if c == nil {
		return false, false
	}
	spec = strings.TrimSuffix(spec, " card")
	switch {
	case strings.HasPrefix(spec, "status:"):
		return false, false
	case strings.HasPrefix(spec, "supertype:"), strings.HasPrefix(spec, "subtype:"):
		return cardHasType(c, spec[strings.Index(spec, ":")+1:]), true
	case strings.HasPrefix(spec, "type:"):
		parts := strings.Split(spec[len("type:"):], "_")
		if len(parts) == 3 && parts[1] == "or" {
			return cardHasType(c, parts[0]) || cardHasType(c, parts[2]), true
		}
		for _, p := range parts {
			if !cardHasType(c, p) {
				return false, true
			}
		}
		return true, true
	case strings.HasPrefix(spec, "non"):
		return !cardHasType(c, strings.TrimPrefix(spec, "non")), true
	case !strings.Contains(spec, " "):
		return cardHasType(c, spec), true
	}
	return false, false
}

// cardTypeCheckTailAllows decides a card_type_check tail against the
// resolution's most recent object.
func cardTypeCheckTailAllows(gs *GameState, spec string) (allow, decided bool) {
	ch := currentChain(gs)
	if ch == nil || len(ch.objects) == 0 {
		// "If it's a Human, ..." after a buff, which records no chain
		// object: "it" is the spell's target.
		if t := announcedPermanentTarget(gs); t != nil {
			return cardTypeCheckHolds(t.Card, spec)
		}
		return false, false
	}
	o := ch.objects[len(ch.objects)-1]
	c := o.card
	if c == nil && o.perm != nil {
		c = o.perm.Card
	}
	return cardTypeCheckHolds(c, spec)
}
