package gameengine

import (
	"regexp"
	"strings"
)

// you_attack_dispatch.go — #1292: "Whenever you attack, …" triggers.
//
// The parser files "whenever you attack" / "whenever you attack with one
// or more creatures" / "… with three or more creatures" / "… a player"
// as you_attack / you_attack_with / you_attack_player, all aliased to the
// creature's own "attack" event. So the trigger fired only from the
// self-attack pool, i.e. only when the bearer was itself an attacking
// creature, once per that creature's attack. A non-creature (Family's
// Favor, Rabble Rousing, Arboreal Alliance, Military Intelligence) or a
// creature that stayed home never triggered (148 corpus triggers).
//
// "Whenever you attack" triggers once each time its controller declares
// one or more attackers, whatever the bearer is. Each bearer controlled by
// the attacking player now fires once per declaration when its attacker
// count condition holds; the self-attack pool skips these so an attacking
// bearer doesn't fire twice. The attacker count rides on the trigger as
// its event amount, so "create that many" reads it (#1290).

var youAttackRE = regexp.MustCompile(`^(?:whenever|when) you attack\b(.*?)(?:,|$)`)

var groupAttackRE = regexp.MustCompile(`^(?:whenever|when) one or more ([a-z]+(?: [a-z]+)?) you control attack(?: a player| an opponent| one or more players)?(?:,|$)`)

var youAttackCountWords = map[string]int{
	"one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7,
}

type youAttackSpec struct {
	ok      bool
	min     int    // attackers needed (default 1)
	exactly int    // >0: exactly this many
	subtype string // attackers counted must have this type ("" = creature)
}

// classifyYouAttack recognises a "whenever you attack" trigger and its
// attacker-count condition. ok=false for anything else, or a condition
// this does not model.
func classifyYouAttack(raw string) youAttackSpec {
	r := strings.ToLower(strings.TrimSpace(raw))
	// "Whenever one or more <creatures|Treefolk|Dragons> you control
	// attack [a player]" is the same event, filed as group_attack and
	// aliased to the bearer's own attack (#1292: Fangorn, The Ur-Dragon,
	// Grand Warlord Radha fired only when the bearer itself attacked).
	if g := groupAttackRE.FindStringSubmatch(r); g != nil {
		sub := attackerNoun(g[1])
		if sub == "?" {
			return youAttackSpec{}
		}
		return youAttackSpec{ok: true, min: 1, subtype: sub}
	}
	m := youAttackRE.FindStringSubmatch(r)
	if m == nil {
		return youAttackSpec{}
	}
	rest := strings.TrimSpace(m[1])
	spec := youAttackSpec{ok: true, min: 1}
	switch {
	case rest == "":
		return spec
	case rest == "a player" || rest == "the player" || strings.HasPrefix(rest, "a player ") ||
		rest == "an opponent" || strings.HasPrefix(rest, "an opponent "):
		return spec
	}
	w, ok := strings.CutPrefix(rest, "with ")
	if !ok {
		return youAttackSpec{}
	}
	f := strings.Fields(w)
	// "with one or more creatures", "with two or more Dinosaurs",
	// "with exactly two creatures", "with creatures".
	switch {
	case len(f) >= 4 && f[1] == "or" && f[2] == "more":
		n, ok := youAttackCountWords[f[0]]
		if !ok {
			return youAttackSpec{}
		}
		spec.min = n
		spec.subtype = attackerNoun(strings.Join(f[3:], " "))
	case len(f) >= 3 && f[0] == "exactly":
		n, ok := youAttackCountWords[f[1]]
		if !ok {
			return youAttackSpec{}
		}
		spec.exactly = n
		spec.subtype = attackerNoun(strings.Join(f[2:], " "))
	case len(f) == 1 && f[0] == "creatures":
	default:
		return youAttackSpec{}
	}
	if spec.subtype == "?" {
		return youAttackSpec{}
	}
	return spec
}

// attackerNoun reduces "creatures" / "dinosaurs" / "other creatures" to a
// type filter: "" for creatures, the singular subtype otherwise, "?" when
// it is something else.
func attackerNoun(s string) string {
	s = strings.TrimSpace(s)
	if s == "creatures" || s == "creature" {
		return ""
	}
	if strings.Contains(s, " ") || s == "" {
		return "?"
	}
	if strings.HasSuffix(s, "ves") {
		return strings.TrimSuffix(s, "ves") + "f"
	}
	return strings.TrimSuffix(s, "s")
}

// isYouAttackTrigger: the self-attack pool must leave this trigger alone.
func isYouAttackTrigger(raw string) bool {
	return classifyYouAttack(raw).ok
}

// fireYouAttackTriggers fires each "whenever you attack" trigger of the
// attacking player's permanents once for this declaration.
func fireYouAttackTriggers(gs *GameState, activeSeat int, declared []*Permanent) {
	if gs == nil || activeSeat < 0 || activeSeat >= len(gs.Seats) || gs.Seats[activeSeat] == nil || len(declared) == 0 {
		return
	}
	bearers := append([]*Permanent(nil), gs.Seats[activeSeat].Battlefield...)
	for _, perm := range bearers {
		if perm == nil || perm.Card == nil || perm.Controller != activeSeat ||
			!presentAtAttackDeclaration(gs, perm) {
			continue
		}
		if HasTriggerHook != nil && HasTriggerHook(perm.Card.DisplayName(), "creature_attacks") {
			continue // per_card owns this card's attack triggers
		}
		for _, ab := range iterAttackTriggers(perm.Card) {
			spec := classifyYouAttack(ab.Raw)
			if !spec.ok || ab.Effect == nil {
				continue
			}
			n := 0
			for _, atk := range declared {
				if atk == nil || atk.Card == nil {
					continue
				}
				if spec.subtype != "" {
					if cardHasSubtype(atk.Card, spec.subtype) || atk.hasType(spec.subtype) {
						n++
					}
				} else if gs.IsCreatureOf(atk) {
					n++
				}
			}
			if (spec.exactly > 0 && n != spec.exactly) || (spec.exactly == 0 && n < spec.min) {
				continue
			}
			gs.LogEvent(Event{
				Kind: "trigger_fires", Seat: perm.Controller,
				Source: perm.Card.DisplayName(), Amount: n,
				Details: map[string]interface{}{"event": "you_attack", "attackers": n, "rule": "603.2"},
			})
			trig := ab
			withTriggerEventCtx(gs, -1, n, func() {
				PushTriggeredAbilityNode(gs, perm, trig)
			})
		}
	}
}
