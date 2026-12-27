package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// attacks_you_triggers.go — "Whenever a creature attacks you [or a
// planeswalker you control], ..." on the defending player's permanents.
//
// The parser exports these as a bare `attack` trigger. The attack
// dispatchers only fire the attacker's own triggers and ally / attached /
// any-creature classes whose actor phrase ends in "attacks,"; the
// defender-scoped "attacks you" wording was deliberately left out, so 22
// corpus cards never triggered (tape r8 g702/g705: Marchesa's Decree's
// attackers lost no life). This fires them once per attacking creature,
// with that creature as the event object and its controller as "that
// player", so "it gets -1/-0" and "that creature's controller loses 1
// life" resolve against the attacker.

var (
	attacksYouHeadRE = regexp.MustCompile(`^whenever a creature (?:an opponent controls )?attacks you(?: or a planeswalker you control)?$`)
	// "that creature's controller loses N life [and you gain N life]" —
	// exported as an untyped residual (Marchesa's Decree, Blood
	// Reckoning, Hissing Miasma, Revenge of Ravens).
	attacksYouLoseLifeRE = regexp.MustCompile(`^(?:that creature's|its) controller loses (\d+) life(?: and you gain (\d+) life)?\.?$`)
)

// attacksYouTrigger reports whether t is a "whenever a creature attacks
// you" trigger, returning the text after the trigger condition.
func attacksYouTrigger(t *gameast.Triggered) (string, bool) {
	if t == nil || t.Effect == nil || !EventEquals(t.Trigger.Event, "attack") {
		return "", false
	}
	raw := strings.ToLower(strings.TrimSpace(t.Raw))
	i := strings.IndexByte(raw, ',')
	if i < 0 || !attacksYouHeadRE.MatchString(strings.TrimSpace(raw[:i])) {
		return "", false
	}
	return strings.TrimSpace(raw[i+1:]), true
}

// attacksYouEffect is t's effect, or a typed LoseLife (+GainLife) when the
// exported effect is an untyped residual of the lose-life tail.
func attacksYouEffect(t *gameast.Triggered, tail string) gameast.Effect {
	if m, ok := t.Effect.(*gameast.ModificationEffect); ok &&
		(m.ModKind == "untyped_effect" || m.ModKind == "parsed_effect_residual") {
		mm := attacksYouLoseLifeRE.FindStringSubmatch(tail)
		if mm == nil {
			return nil
		}
		n, _ := strconv.Atoi(mm[1])
		lose := &gameast.LoseLife{Amount: *gameast.NumInt(n), Target: gameast.Filter{Base: "that_player"}}
		if mm[2] == "" {
			return lose
		}
		g, _ := strconv.Atoi(mm[2])
		return &gameast.Sequence{Items: []gameast.Effect{lose,
			&gameast.GainLife{Amount: *gameast.NumInt(g), Target: gameast.Filter{Base: "you"}}}}
	}
	return t.Effect
}

// fireAttacksYouTriggers dispatches the defending players' "whenever a
// creature attacks you" triggers for the declared attackers.
func fireAttacksYouTriggers(gs *GameState, declared []*Permanent) {
	if gs == nil {
		return
	}
	for _, atk := range declared {
		if atk == nil || atk.Card == nil {
			continue
		}
		def, ok := AttackerDefender(atk)
		if !ok || def < 0 || def >= len(gs.Seats) || gs.Seats[def] == nil {
			continue
		}
		bearers := append([]*Permanent(nil), gs.Seats[def].Battlefield...)
		for _, p := range bearers {
			if p == nil || p.Card == nil || p.Card.AST == nil || p.PhasedOut || p == atk ||
				!presentAtAttackDeclaration(gs, p) {
				continue
			}
			for _, t := range iterAttackTriggers(p.Card) {
				tail, ok := attacksYouTrigger(t)
				if !ok {
					continue
				}
				if PerCardOwnsTrigger(p.Card.DisplayName(), "creature_attacks") || gs.HasLostAllAbilities(p) {
					continue
				}
				eff := attacksYouEffect(t, tail)
				if eff == nil {
					continue
				}
				node := t
				if eff != t.Effect {
					cp := *t
					cp.Effect = eff
					node = &cp
				}
				gs.LogEvent(Event{
					Kind: "trigger_fires", Seat: p.Controller, Source: p.Card.DisplayName(),
					Details: map[string]interface{}{"event": "attacks_you", "attacker": atk.Card.DisplayName(), "rule": "603.2"},
				})
				withTriggerEventPerm(gs, atk.Controller, 0, atk, func() {
					PushTriggeredAbilityNode(gs, p, node)
				})
			}
		}
	}
}
