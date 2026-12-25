package gameengine

import (
	"regexp"
	"strconv"
	"strings"
)

// self_combat_gates.go — #1468: a creature's own "can't attack [or block]
// unless <condition>" where the condition is about the game state, not about
// what the defending player controls (self_attack_unless.go has that one).
//
//	Rhonas the Indomitable  "can't attack or block unless you control another creature with power 4 or greater"
//	Steelclad Serpent       "can't attack unless you control another artifact"
//	Mogg Toady              "can't attack unless you control more creatures than defending player"
//	Goblin Cohort           "can't attack unless you've cast a creature spell this turn"
//	Kefnet / Hazoret        "can't attack or block unless you have seven or more / one or fewer cards in hand"
//	Bontu                   "can't attack or block unless a creature died under your control this turn"
//	Chained Throatseeker    "can't attack unless defending player is poisoned"
//	Crown-Hunter Hireling   "can't attack unless defending player is the monarch"
//
// The static was read by nothing, so these creatures attacked and blocked
// freely. The condition is checked live, at declaration. A condition this
// doesn't recognise leaves the restriction off, as before (fail closed).
// Gates that depend on the other attackers or blockers ("can't attack
// alone", "unless at least two other creatures attack") are not handled.

// combatGate reports whether p may attack (or block) now. other is the
// defending player for an attack and the attacking player for a block.
type combatGate func(gs *GameState, p *Permanent, other int) bool

var (
	reCombatUnless        = regexp.MustCompile(`^can't (attack or block|attack|block) unless (.+)$`)
	reGateMoreThan        = regexp.MustCompile(`^you control more (creatures|lands|artifacts) than (defending|attacking) player$`)
	reGateCount           = regexp.MustCompile(`^you control (?:at least )?(\w+) (?:or more )?(other )?(\w+)$`)
	reGateControlOne      = regexp.MustCompile(`^you control (another|an?) (.+)$`)
	reGateHand            = regexp.MustCompile(`^you have (\w+) or (fewer|more) cards in hand$`)
	reGateCastThisTurn    = regexp.MustCompile(`^you've cast an? (creature|noncreature) spell this turn$`)
	reGatePowerAtLeast    = regexp.MustCompile(`^its power is (\w+) or greater$`)
	reGateCountersAtLeast = regexp.MustCompile(`^it has (\w+) or more \+1/\+1 counters on it$`)
	reGateWithPower       = regexp.MustCompile(`^creatures? with power (\w+) or greater$`)
	reGatePT              = regexp.MustCompile(`^(\d+)/(\d+) creatures?$`)
)

// parseCombatGate turns the condition after "unless" into a gate.
func parseCombatGate(cond string) (combatGate, bool) {
	cond = strings.TrimSpace(cond)
	switch cond {
	case "a creature died under your control this turn":
		return func(gs *GameState, p *Permanent, _ int) bool {
			return seatOK(gs, p.Controller) && gs.Seats[p.Controller].Turn.CreaturesDied > 0
		}, true
	case "you have the city's blessing":
		return func(gs *GameState, p *Permanent, _ int) bool { return HasCitysBlessing(gs, p.Controller) }, true
	case "defending player is poisoned":
		return func(gs *GameState, _ *Permanent, other int) bool {
			return seatOK(gs, other) && gs.Seats[other].PoisonCounters > 0
		}, true
	case "defending player is the monarch":
		return func(gs *GameState, _ *Permanent, other int) bool { return seatOK(gs, other) && IsMonarch(gs, other) }, true
	case "it's equipped":
		return func(gs *GameState, p *Permanent, _ int) bool { return permanentIsEquipped(gs, p) }, true
	case "an opponent has been dealt damage this turn":
		return func(gs *GameState, p *Permanent, _ int) bool {
			for _, o := range gs.Opponents(p.Controller) {
				if seatOK(gs, o) && gs.Seats[o].Turn.DamageReceived > 0 {
					return true
				}
			}
			return false
		}, true
	case "a player has no cards in hand":
		return func(gs *GameState, _ *Permanent, _ int) bool {
			for _, s := range gs.Seats {
				if s != nil && !s.Lost && !s.LeftGame && len(s.Hand) == 0 {
					return true
				}
			}
			return false
		}, true
	}
	if m := reGateMoreThan.FindStringSubmatch(cond); m != nil {
		kind := strings.TrimSuffix(m[1], "s")
		return func(gs *GameState, p *Permanent, other int) bool {
			if !seatOK(gs, other) {
				return false
			}
			return countControlledOfType(gs, p.Controller, kind, nil) > countControlledOfType(gs, other, kind, nil)
		}, true
	}
	if m := reGateHand.FindStringSubmatch(cond); m != nil {
		n, ok := gateInt(m[1])
		if !ok {
			return nil, false
		}
		fewer := m[2] == "fewer"
		return func(gs *GameState, p *Permanent, _ int) bool {
			if !seatOK(gs, p.Controller) {
				return false
			}
			h := len(gs.Seats[p.Controller].Hand)
			if fewer {
				return h <= n
			}
			return h >= n
		}, true
	}
	if m := reGateCastThisTurn.FindStringSubmatch(cond); m != nil {
		wantCreature := m[1] == "creature"
		return func(gs *GameState, p *Permanent, _ int) bool {
			if !seatOK(gs, p.Controller) {
				return false
			}
			for _, c := range gs.Seats[p.Controller].Turn.Casts {
				isCreature := false
				for _, t := range c.Types {
					if strings.EqualFold(t, "creature") {
						isCreature = true
						break
					}
				}
				if isCreature == wantCreature {
					return true
				}
			}
			return false
		}, true
	}
	if m := reGatePowerAtLeast.FindStringSubmatch(cond); m != nil {
		n, ok := gateInt(m[1])
		if !ok {
			return nil, false
		}
		return func(gs *GameState, p *Permanent, _ int) bool { return gs.PowerOf(p) >= n }, true
	}
	if m := reGateCountersAtLeast.FindStringSubmatch(cond); m != nil {
		n, ok := gateInt(m[1])
		if !ok {
			return nil, false
		}
		return func(_ *GameState, p *Permanent, _ int) bool { return p.Counters["+1/+1"] >= n }, true
	}
	if m := reGateControlOne.FindStringSubmatch(cond); m != nil {
		another := m[1] == "another"
		pred, ok := parseControlledObject(m[2])
		if !ok {
			return nil, false
		}
		return func(gs *GameState, p *Permanent, _ int) bool {
			return countControlled(gs, p.Controller, func(q *Permanent) bool {
				return (!another || q != p) && pred(gs, q)
			}) > 0
		}, true
	}
	if m := reGateCount.FindStringSubmatch(cond); m != nil {
		n, ok := gateInt(m[1])
		if !ok || n <= 0 {
			return nil, false
		}
		other := m[2] != ""
		noun := attackerNoun(m[3])
		var pred func(*GameState, *Permanent) bool
		switch noun {
		case "":
			pred = func(gs *GameState, q *Permanent) bool { return gs.HasTypeOf(q, "creature") }
		case "?":
			return nil, false
		default:
			pred = controlledWordPred(noun)
		}
		return func(gs *GameState, p *Permanent, _ int) bool {
			return countControlled(gs, p.Controller, func(q *Permanent) bool {
				return (!other || q != p) && pred(gs, q)
			}) >= n
		}, true
	}
	return nil, false
}

// parseControlledObject reads "artifact", "giant", "knight or a soldier",
// "creature with power 4 or greater", "1/1 creature".
func parseControlledObject(phrase string) (func(*GameState, *Permanent) bool, bool) {
	phrase = strings.TrimSpace(phrase)
	if m := reGateWithPower.FindStringSubmatch(phrase); m != nil {
		n, ok := gateInt(m[1])
		if !ok {
			return nil, false
		}
		return func(gs *GameState, q *Permanent) bool {
			return gs.HasTypeOf(q, "creature") && gs.PowerOf(q) >= n
		}, true
	}
	if m := reGatePT.FindStringSubmatch(phrase); m != nil {
		pw, _ := gateInt(m[1])
		tg, _ := gateInt(m[2])
		return func(gs *GameState, q *Permanent) bool {
			return gs.HasTypeOf(q, "creature") && gs.PowerOf(q) == pw && gs.ToughnessOf(q) == tg
		}, true
	}
	var preds []func(*GameState, *Permanent) bool
	for _, part := range strings.Split(phrase, " or ") {
		words := strings.Fields(part)
		if len(words) > 0 && (words[0] == "a" || words[0] == "an") {
			words = words[1:]
		}
		if len(words) != 1 {
			return nil, false
		}
		if _, isColor := attackUnlessColorWord[words[0]]; isColor {
			return nil, false
		}
		preds = append(preds, controlledWordPred(words[0]))
	}
	if len(preds) == 0 {
		return nil, false
	}
	return func(gs *GameState, q *Permanent) bool {
		for _, p := range preds {
			if p(gs, q) {
				return true
			}
		}
		return false
	}, true
}

// controlledWordPred matches a card type ("artifact", "land") or a subtype
// ("giant", "wolf"), through the layer system.
func controlledWordPred(word string) func(*GameState, *Permanent) bool {
	switch word {
	case "creature", "artifact", "enchantment", "land", "planeswalker", "battle":
		return func(gs *GameState, q *Permanent) bool { return gs.HasTypeOf(q, word) }
	case "permanent":
		return func(*GameState, *Permanent) bool { return true }
	}
	return func(gs *GameState, q *Permanent) bool { return groupCDHasSubtype(gs, q, word) }
}

func countControlled(gs *GameState, seat int, pred func(*Permanent) bool) int {
	if !seatOK(gs, seat) {
		return 0
	}
	n := 0
	for _, q := range gs.Seats[seat].Battlefield {
		if q != nil && !q.PhasedOut && pred(q) {
			n++
		}
	}
	return n
}

func countControlledOfType(gs *GameState, seat int, kind string, except *Permanent) int {
	return countControlled(gs, seat, func(q *Permanent) bool { return q != except && gs.HasTypeOf(q, kind) })
}

// gateInt reads a count written as a word ("seven") or as digits ("4").
func gateInt(s string) (int, bool) {
	if n, ok := wordToInt(s); ok {
		return n, true
	}
	n, err := strconv.Atoi(s)
	return n, err == nil
}

func seatOK(gs *GameState, seat int) bool {
	return gs != nil && seat >= 0 && seat < len(gs.Seats) && gs.Seats[seat] != nil
}

// permanentIsEquipped reports whether an Equipment is attached to p.
func permanentIsEquipped(gs *GameState, p *Permanent) bool {
	if gs == nil || p == nil {
		return false
	}
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, q := range s.Battlefield {
			if q != nil && q.AttachedTo == p && q.Card != nil && cardHasType(q.Card, "equipment") {
				return true
			}
		}
	}
	return false
}

// attackGatesAllow reports whether p's own attack gates allow it to attack
// defender.
func attackGatesAllow(gs *GameState, r selfCombatRestrictions, p *Permanent, defender int) bool {
	for _, g := range r.attackGates {
		if !g(gs, p, defender) {
			return false
		}
	}
	return true
}

// blockGatesAllow reports whether p's own block gates allow it to block a
// creature controlled by attackingPlayer.
func blockGatesAllow(gs *GameState, r selfCombatRestrictions, p *Permanent, attackingPlayer int) bool {
	for _, g := range r.blockGates {
		if !g(gs, p, attackingPlayer) {
			return false
		}
	}
	return true
}

// addCombatGate records "can't attack [or block] unless <cond>" from rest;
// it reports whether rest had that shape.
func addCombatGate(out *selfCombatRestrictions, rest string) bool {
	m := reCombatUnless.FindStringSubmatch(rest)
	if m == nil {
		return false
	}
	g, ok := parseCombatGate(m[2])
	if !ok {
		return true
	}
	if m[1] != "block" {
		out.attackGates = append(out.attackGates, g)
	}
	if m[1] != "attack" {
		out.blockGates = append(out.blockGates, g)
	}
	return true
}
