package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// pronoun_combat_prevention.go — "Prevent all combat damage that would be
// dealt to and dealt by that creature this turn." (Maze of Ith, after
// "Untap target attacking creature"; and the "dealt by" / "dealt to" forms.)
//
// The export keeps the sentence as a separate Prevent static with no
// target, and the Prevent resolver read any untargeted "prevent all" as a
// global Fog, so Maze of Ith stopped every creature's combat damage. The
// sentence names the creature the ability's first sentence acted on. It is
// recognised from the static's text and resolves as two per-creature marks
// for this turn, read where combat damage is dealt.

var rePronounCombatPrevent = regexp.MustCompile(`^prevent all combat damage that would be dealt (to and dealt by|by|to) (?:that creature|it) this turn$`)

const pronounCombatPreventKind = "prevent_combat_damage_pronoun"

// pronounCombatPreventionEffect maps the static to its effect, or nil.
func pronounCombatPreventionEffect(st *gameast.Static) gameast.Effect {
	if st == nil || st.Condition != nil || st.Modification == nil {
		return nil
	}
	m := rePronounCombatPrevent.FindStringSubmatch(strings.TrimSuffix(strings.ToLower(strings.TrimSpace(st.Raw)), "."))
	if m == nil {
		return nil
	}
	return &gameast.ModificationEffect{ModKind: pronounCombatPreventKind, Args: []interface{}{m[1]}}
}

// resolvePronounCombatPrevention marks the referent creature.
func resolvePronounCombatPrevention(gs *GameState, src *Permanent, e *gameast.ModificationEffect) {
	p := pronounReferent(gs, gameast.Filter{Base: "that_creature"})
	if p == nil {
		p = chainReferentPermanent(gs)
	}
	if p == nil {
		return
	}
	which, _ := e.Args[0].(string)
	if p.Flags == nil {
		p.Flags = map[string]int{}
	}
	if which != "to" {
		p.Flags["prevent_combat_damage_by_turn"] = gs.Turn + 1
	}
	if which != "by" {
		p.Flags["prevent_combat_damage_to_turn"] = gs.Turn + 1
	}
	gs.LogEvent(Event{
		Kind:   "prevent",
		Seat:   controllerSeat(src),
		Source: sourceName(src),
		Details: map[string]interface{}{
			"target_card": p.Card.DisplayName(),
			"scope":       which,
			"rule":        "615.1",
		},
	})
}

// combatDamageDealtByPrevented: src's combat damage this turn is prevented.
func combatDamageDealtByPrevented(gs *GameState, src *Permanent) bool {
	return gs != nil && src != nil && src.Flags != nil && src.Flags["prevent_combat_damage_by_turn"] == gs.Turn+1
}

// combatDamageDealtToPrevented: combat damage dealt to p this turn is
// prevented.
func combatDamageDealtToPrevented(gs *GameState, p *Permanent) bool {
	return gs != nil && p != nil && p.Flags != nil && p.Flags["prevent_combat_damage_to_turn"] == gs.Turn+1
}

func logPronounCombatPrevented(gs *GameState, src *Permanent, amount int, target string) {
	gs.LogEvent(Event{
		Kind:   "damage_prevented",
		Seat:   src.Controller,
		Source: src.Card.DisplayName(),
		Amount: amount,
		Details: map[string]interface{}{
			"target": target,
			"reason": "combat_damage_prevented_this_turn",
			"rule":   "615.1",
		},
	})
}
