package gameengine

import (
	"regexp"
	"strconv"
	"strings"
)

// residual_event_object_action.go — a later sentence acting on the
// trigger's event object by pronoun:
//
//	Slow Motion   "that player sacrifices that creature"
//	Soul Tithe    "that player sacrifices it"
//	Paralyze      "untap the creature"
//	Mind Whip     "... and you tap that creature"
//
// The object is the resolving trigger's event object (the enchanted
// permanent for an "upkeep of enchanted creature's controller" trigger,
// bound by unless_pay_residual.go). With no event object recorded the
// text is left alone.

var (
	reEventObjTap  = regexp.MustCompile(`^(?:you )?(tap|untap) (?:the|that) (?:creature|land|permanent|artifact|enchantment)$`)
	reEventObjSac  = regexp.MustCompile(`^that player sacrifices (?:it|that (?:creature|land|permanent|artifact|enchantment))$`)
	reEventObjPump = regexp.MustCompile(`^(that creature|they) gets? (?:an )?(?:additional )?\+(\d+)/\+(\d+) until end of turn$`)
)

// pumpUntilEOT gives p +pow/+tough until end of turn.
func pumpUntilEOT(gs *GameState, src, p *Permanent, pow, tough int) {
	p.Modifications = append(p.Modifications, Modification{Power: pow, Toughness: tough, Duration: "until_end_of_turn", Timestamp: gs.NextTimestamp()})
	gs.LogEvent(Event{Kind: "buff", Source: sourceName(src), Amount: pow,
		Details: map[string]interface{}{"target_card": p.Card.DisplayName(), "power": pow, "toughness": tough, "duration": "until_end_of_turn"}})
	gs.InvalidateCharacteristicsCache()
}

// resolvePumpPronoun: "that creature gets an additional +4/+4 until end of
// turn" (Wild Might: the spell's target) and "they get an additional
// +0/+2 until end of turn" (Rhystic Shield: the creatures its controller
// controls, the "they" of the sentence before).
func resolvePumpPronoun(gs *GameState, src *Permanent, low string) bool {
	m := reEventObjPump.FindStringSubmatch(low)
	if m == nil {
		return false
	}
	pow, _ := strconv.Atoi(m[2])
	tough, _ := strconv.Atoi(m[3])
	if m[1] == "they" {
		seat := controllerSeat(src)
		if seat < 0 || seat >= len(gs.Seats) || currentResolvingSpell(gs, src) == nil {
			return false
		}
		for _, p := range gs.Seats[seat].Battlefield {
			if p != nil && p.IsCreature() && !p.PhasedOut {
				pumpUntilEOT(gs, src, p, pow, tough)
			}
		}
		return true
	}
	target := resolvingTriggerEventPerm(gs)
	if sp := currentResolvingSpell(gs, src); target == nil && sp != nil {
		for _, t := range sp.Targets {
			if t.Kind == TargetKindPermanent && t.Permanent != nil {
				target = t.Permanent
				break
			}
		}
	}
	if target == nil || !permanentOnBattlefield(gs, target) {
		return false
	}
	pumpUntilEOT(gs, src, target, pow, tough)
	return true
}

var (
	reDiedCardToHand = regexp.MustCompile(`^return (?:it|that card) to (?:your|its owner's) hand$`)
	reDiedCardSteal  = regexp.MustCompile(`^(?:put|return) (?:it|that card) (?:onto|to) the battlefield under your control$`)
)

// resolveDiedCardAction: "return it to your hand" (Athreos) and "put that
// card onto the battlefield under your control" (Prince of Thralls) on the
// card a death / to-graveyard trigger saw, while it is still in its
// owner's graveyard.
func resolveDiedCardAction(gs *GameState, src *Permanent, low string) bool {
	toHand := reDiedCardToHand.MatchString(low)
	steal := reDiedCardSteal.MatchString(low)
	if !toHand && !steal {
		return false
	}
	obj := resolvingTriggerEventObject(gs)
	if obj == nil || obj.Card == nil || permanentOnBattlefield(gs, obj) {
		return false
	}
	c := obj.Card
	owner := c.Owner
	if owner < 0 || owner >= len(gs.Seats) {
		return false
	}
	inGY := false
	for _, g := range gs.Seats[owner].Graveyard {
		if g == c {
			inGY = true
			break
		}
	}
	if !inGY {
		return true // it left the graveyard: nothing to do
	}
	if toHand {
		MoveCard(gs, c, owner, "graveyard", "hand", sourceName(src))
		return true
	}
	ReanimateCardUnderControl(gs, c, owner, controllerSeat(src), false, sourceName(src))
	return true
}

var reLifeEqualSpellMV = regexp.MustCompile(`^(that player|you) (loses?|gains?) life equal to (?:that|the) spell's mana value$`)

// resolveLifeEqualSpellMV: "that player loses life equal to that spell's
// mana value" (The Frightful Four) — the cast trigger's spell.
func resolveLifeEqualSpellMV(gs *GameState, src *Permanent, low string) bool {
	m := reLifeEqualSpellMV.FindStringSubmatch(low)
	if m == nil {
		return false
	}
	sp := resolvingTriggerEventSpell(gs)
	if sp == nil {
		return false
	}
	seat := controllerSeat(src)
	if m[1] == "that player" {
		s, ok := thatPlayerEventSeat(gs)
		if !ok {
			return false
		}
		seat = s
	}
	n := stackItemManaValue(sp)
	if n <= 0 {
		return true
	}
	if strings.HasPrefix(m[2], "lose") {
		LoseLife(gs, seat, n, sourceName(src))
	} else {
		GainLife(gs, seat, n, sourceName(src))
	}
	return true
}

var reTheyGainControlOfThis = regexp.MustCompile(`^(?:they|that player) gains? control of (?:this creature|this permanent|this artifact|~)$`)

// resolveTheyGainControlOfThis: "If the player does, they gain control of
// this creature" (Emberwilde Djinn).
func resolveTheyGainControlOfThis(gs *GameState, src *Permanent, low string) bool {
	if !reTheyGainControlOfThis.MatchString(low) {
		return false
	}
	seat, ok := thatPlayerEventSeat(gs)
	if !ok || src == nil || !permanentOnBattlefield(gs, src) {
		return false
	}
	if src.Controller != seat {
		old := src.Controller
		ApplyControlChange(gs, src, seat)
		gs.LogEvent(Event{Kind: "gain_control", Seat: seat, Target: old, Source: sourceName(src),
			Details: map[string]interface{}{"target_card": src.Card.DisplayName()}})
	}
	return true
}

var reThatPlayerBouncesOwn = regexp.MustCompile(`^(?:they|that player) returns? a permanent they control to its owner's hand$`)

func resolveEventObjectActionResidual(gs *GameState, src *Permanent, raw string) bool {
	low := strings.TrimRight(strings.ToLower(strings.TrimSpace(raw)), ". ")
	if resolveDiedCardAction(gs, src, low) {
		return true
	}
	if resolveLifeEqualSpellMV(gs, src, low) {
		return true
	}
	if resolveTheyGainControlOfThis(gs, src, low) {
		return true
	}
	// "they return a permanent they control to its owner's hand"
	// (Umbilicus): the event player chooses one of their own.
	if reThatPlayerBouncesOwn.MatchString(low) {
		seat, ok := thatPlayerEventSeat(gs)
		if !ok {
			return false
		}
		var mine []*Permanent
		for _, p := range gs.Seats[seat].Battlefield {
			if p != nil && !p.PhasedOut {
				mine = append(mine, p)
			}
		}
		if v := ChooseForcedSacrifice(gs, seat, mine, sourceName(src)); v != nil {
			BouncePermanent(gs, v, src, "hand")
		}
		return true
	}
	if resolvePumpPronoun(gs, src, low) {
		return true
	}
	// "<sentence> and you tap that creature" (Mind Whip).
	if i := strings.LastIndex(low, " and you "); i > 0 && reEventObjTap.MatchString(low[i+len(" and "):]) {
		if resolvingTriggerEventPerm(gs) == nil {
			return false
		}
		if !resolveResidualByText(gs, src, low[:i]) {
			return false
		}
		return resolveEventObjectActionResidual(gs, src, low[i+len(" and "):])
	}
	perm := resolvingTriggerEventPerm(gs)
	if perm == nil || !permanentOnBattlefield(gs, perm) {
		return false
	}
	if m := reEventObjTap.FindStringSubmatch(low); m != nil {
		if m[1] == "tap" {
			if !perm.Tapped {
				perm.Tapped = true
				gs.LogEvent(Event{Kind: "tap", Seat: controllerSeat(src), Target: perm.Controller, Source: sourceName(src),
					Details: map[string]interface{}{"target_card": perm.Card.DisplayName()}})
			}
		} else if perm.Tapped {
			perm.Tapped = false
			gs.LogEvent(Event{Kind: "untap", Seat: controllerSeat(src), Target: perm.Controller, Source: sourceName(src),
				Details: map[string]interface{}{"target_card": perm.Card.DisplayName()}})
		}
		return true
	}
	if reEventObjSac.MatchString(low) {
		if seat, ok := thatPlayerEventSeat(gs); !ok || seat != perm.Controller {
			return false
		}
		SacrificePermanent(gs, perm, sourceName(src))
		return true
	}
	return false
}
