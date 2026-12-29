package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// The parser reduces every "prevent all ... damage ... this turn" sentence to
// the same Prevent node, whoever it protects. This file reads the sentence
// back from the source card for the ones that protect only "you".

var rePreventAllToYou = regexp.MustCompile(`prevent all (combat )?damage that would be dealt to you(?: and (?:planeswalkers|permanents) you control)? this turn( by sources you don't control)?\.?$`)

// appliesToSource reports whether the shield covers damage from src.
func (s *PreventionShield) appliesToSource(src *Permanent, combat bool) bool {
	if s.CombatOnly && !combat {
		return false
	}
	if s.OnlySource != nil && s.OnlySource != src {
		return false
	}
	if s.OthersSourcesOnly && src != nil && src.Controller == s.TargetSeat {
		return false
	}
	return true
}

// shieldControllerFromText protects src's controller for the turn when src's
// "prevent all damage" sentence covers only that player. It reports false, and
// does nothing, when the sentence covers something else.
func shieldControllerFromText(gs *GameState, src *Permanent) bool {
	if gs == nil || src == nil || src.Card == nil || src.Card.AST == nil {
		return false
	}
	seat := controllerSeat(src)
	if seat < 0 || seat >= len(gs.Seats) {
		return false
	}
	var match []string
	reflects := false
	for _, ab := range src.Card.AST.Abilities {
		raw := strings.ToLower(strings.TrimSpace(abilityRaw(ab)))
		if m := rePreventAllToYou.FindStringSubmatch(raw); m != nil {
			match = m
		} else if strings.Contains(raw, "prevent all") {
			return false // two different sentences: can't tell which one resolved
		}
		if strings.HasPrefix(raw, "if damage from a creature source is prevented this way") {
			reflects = true
		}
	}
	if match == nil {
		return false
	}
	shield := PreventionShield{
		TargetSeat:        seat,
		Amount:            -1,
		SourceCard:        src.Card.DisplayName(),
		ExpiresEndOfTurn:  true,
		CombatOnly:        match[1] != "",
		OthersSourcesOnly: match[2] != "",
	}
	if reflects {
		shield.AfterPrevent = func(gs *GameState, dealer *Permanent, amount int) {
			reflectPreventedDamage(gs, seat, src, dealer, amount)
		}
	}
	AddPreventionShield(gs, shield)
	return true
}

// reflectPreventedDamage: Comeuppance deals the prevented damage to the
// creature it came from, or to the controller of a noncreature source.
func reflectPreventedDamage(gs *GameState, seat int, spell, dealer *Permanent, amount int) {
	if dealer == nil || amount <= 0 {
		return
	}
	from := &Permanent{Card: spell.Card, Controller: seat, Owner: seat, Flags: map[string]int{}}
	if !dealer.IsCreature() {
		DealDamage(gs, dealer.Controller, amount, spell.Card.DisplayName())
		return
	}
	for _, p := range gs.Seats[dealer.Controller].Battlefield {
		if p == dealer {
			applyDamage(gs, from, Target{Kind: TargetKindPermanent, Permanent: dealer}, amount)
			return
		}
	}
}

// fireDamageToYouPrevented fires "whenever damage that would be dealt to you
// is prevented" (Selfless Squire) with the prevented amount.
func fireDamageToYouPrevented(gs *GameState, seat, amount int) {
	if amount <= 0 {
		return
	}
	for _, p := range append([]*Permanent(nil), gs.Seats[seat].Battlefield...) {
		if p == nil || p.PhasedOut || p.Card == nil || p.Card.AST == nil || IsFaceDown(p) || gs.HasLostAllAbilities(p) {
			continue
		}
		for _, ab := range p.Card.AST.Abilities {
			trig, ok := ab.(*gameast.Triggered)
			if !ok || trig.Trigger.Event != "damage_to_x_prevented" ||
				!strings.Contains(strings.ToLower(trig.Raw), "dealt to you is prevented") {
				continue
			}
			withTriggerEventCtx(gs, seat, amount, func() { PushTriggeredAbilityNode(gs, p, trig) })
		}
	}
}
