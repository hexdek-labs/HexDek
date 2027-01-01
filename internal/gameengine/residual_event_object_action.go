package gameengine

import (
	"regexp"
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
	reEventObjTap = regexp.MustCompile(`^(?:you )?(tap|untap) (?:the|that) (?:creature|land|permanent|artifact|enchantment)$`)
	reEventObjSac = regexp.MustCompile(`^that player sacrifices (?:it|that (?:creature|land|permanent|artifact|enchantment))$`)
)

func resolveEventObjectActionResidual(gs *GameState, src *Permanent, raw string) bool {
	low := strings.TrimRight(strings.ToLower(strings.TrimSpace(raw)), ". ")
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
