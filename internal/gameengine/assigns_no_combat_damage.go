package gameengine

import (
	"regexp"
	"strings"
)

// assigns_no_combat_damage.go — "this creature assigns no combat damage
// this turn" (Ophidian, Bone Dancer, Dwarven Vigilantes, Farrel's Zealot,
// Floral Spuzzem, Kukemssa Pirates, Orcish Squatters, Stromgald Spy, the
// Laccoliths: "... If you do, this creature assigns no combat damage this
// turn"; Master of Cruelties: "this combat").
//
// The exporter compiles the sentence to no_combat_damage_this_turn, which
// resolveModificationEffect implemented as the Fog flag: once Ophidian
// drew its card, no creature on any side dealt combat damage for the rest
// of the turn. Only that creature assigns none: it is marked, and
// DealCombatDamageStep skips it as an attacker and as a blocker. The mark
// goes at cleanup (CR 514.2); "this combat" is read as the rest of the
// turn (the same unless there is an additional combat).

const flagNoCombatDamageEOT = "no_combat_damage_eot"

var reAssignsNoCombatDamage = regexp.MustCompile(`^(this creature|~|it|that creature|the attacking creature) assigns no combat damage this (?:turn|combat)(?: and (.+))?$`)

// markNoCombatDamage marks p as assigning no combat damage this turn.
func markNoCombatDamage(gs *GameState, src, p *Permanent) bool {
	if gs == nil || p == nil || !permanentOnBattlefield(gs, p) {
		return false
	}
	if p.Flags == nil {
		p.Flags = map[string]int{}
	}
	p.Flags[flagNoCombatDamageEOT] = 1
	gs.LogEvent(Event{
		Kind: "no_combat_damage", Seat: p.Controller, Source: sourceName(src),
		Details: map[string]interface{}{"target_card": p.Card.DisplayName()},
	})
	return true
}

// assignsNoCombatDamage reports whether p was marked this turn.
func assignsNoCombatDamage(p *Permanent) bool {
	return p != nil && p.Flags != nil && p.Flags[flagNoCombatDamageEOT] != 0
}

// resolveAssignsNoCombatDamageText is the residual-text arm. "It" / "the
// attacking creature" is the creature the trigger is about when that is
// another object (Farrel's Mantle's enchanted attacker), else the source.
func resolveAssignsNoCombatDamageText(gs *GameState, src *Permanent, raw string) bool {
	m := reAssignsNoCombatDamage.FindStringSubmatch(strings.TrimRight(strings.ToLower(strings.TrimSpace(raw)), ". "))
	if m == nil || src == nil {
		return false
	}
	target := src
	switch m[1] {
	case "it", "that creature", "the attacking creature":
		if ep := eventObjectOther(gs, src); ep != nil {
			target = ep
		} else if src.AttachedTo != nil {
			target = src.AttachedTo
		}
	}
	markNoCombatDamage(gs, src, target)
	// "... and defending player loses 4 life" (Lim-Dûl's Paladin, Keeper
	// of Tresserhorn): the rest of the sentence, a strictly shorter text.
	if rest := strings.TrimSpace(m[2]); rest != "" {
		resolveResidualByText(gs, src, rest)
	}
	return true
}
