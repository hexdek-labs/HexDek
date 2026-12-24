package gameengine

import (
	"github.com/hexdek/hexdek/internal/gameast"
	"strings"
)

func normalizedMillResidual(raw string) string {
	return strings.ToLower(strings.TrimRight(strings.TrimSpace(raw), "."))
}

func isDrawThenSelfCounter(raw string) bool {
	switch normalizedMillResidual(raw) {
	case "draw a card, then put a +1/+1 counter on this creature", "draw a card, then put a +1/+1 counter on ~", "draw a card, then put a +1/+1 counter on this permanent":
		return true
	}
	return false
}

// FireNonlandMillASTTriggers handles the currently supported unqualified
// nonland-mill draw/counter effect shape. Other qualifiers and context-
// dependent effects need their own matching/operand support; do not fire a
// residual merely because it shares a broad parser event label.
func FireNonlandMillASTTriggers(gs *GameState, nonland int) {
	if gs == nil || nonland <= 0 {
		return
	}
	defer EndTriggerBatch(gs, BeginTriggerBatch(gs))
	for _, seat := range gs.Seats {
		if seat == nil || seat.Lost || seat.LeftGame {
			continue
		}
		for _, p := range seat.Battlefield {
			if p == nil || p.Card == nil || p.Card.AST == nil || p.PhasedOut || IsFaceDown(p) {
				continue
			}
			if PerCardOwnsTrigger(p.Card.DisplayName(), "cards_milled", "one_or_more_milled") {
				continue
			}
			for _, a := range p.Card.AST.Abilities {
				trig, ok := a.(*gameast.Triggered)
				if !ok || !EventEquals(trig.Trigger.Event, "one_or_more_milled") {
					continue
				}
				if !strings.HasPrefix(strings.ToLower(trig.Raw), "whenever one or more nonland cards are milled,") {
					continue
				}
				mod, ok := trig.Effect.(*gameast.ModificationEffect)
				if !ok || mod.ModKind != "parsed_effect_residual" || !isDrawThenSelfCounter(modArgString(mod.Args, 0)) {
					continue
				}
				if gs.HasLostAllAbilities(p) {
					continue
				}
				// Retain the original AST node for the existing once-per-turn
				// identity and stack trigger machinery.
				PushTriggeredAbilityNode(gs, p, trig)
			}
		}
	}
}

// This exact residual is a mandatory draw followed by a counter on the
// source, not an optional draw or a condition on a successful draw.
func resolveDrawThenSelfCounter(gs *GameState, src *Permanent, raw string) bool {
	if !isDrawThenSelfCounter(raw) || gs == nil || src == nil {
		return false
	}
	controller := controllerSeat(src)
	if item := gs.currentResolution(); item != nil && item.Source == src && (item.Kind == "triggered" || item.Kind == "activated") {
		controller = item.Controller
	}
	if SeatHasLeftGame(gs, controller) {
		return true
	}
	DrawN(gs, controller, 1, src)
	if !src.PhasedOut && permanentOnBattlefield(gs, src) {
		PutCountersTriggered(gs, src, "+1/+1", 1, src)
	}
	return true
}
