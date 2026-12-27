package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// untyped_optional_cost.go — "<trigger remnant>, you may pay <cost>. If
// you do, ..." when the first sentence reaches the engine as an
// untyped_effect.
//
//	Kalastria Highborn  "Whenever this or another Vampire you control dies,
//	                     you may pay {B}. If you do, target player loses 2
//	                     life and you gain 2 life."
//	Circle of Affliction "Whenever a source of the chosen color deals damage
//	                     to you, you may pay {1}. If you do, ..."
//	Savra               "Whenever you sacrifice a black creature, you may
//	                     pay 2 life. If you do, each other player
//	                     sacrifices a creature."
//	Phyrexian Dragon Engine "When this creature enters from your graveyard,
//	                     you may discard your hand. If you do, draw three
//	                     cards."
//
// The exporter leaves the tail of the trigger condition in front of the
// optional cost ("vampire you control dies, you may pay {b}") and files
// the sentence as an untyped_effect. Nothing paid the cost and nothing
// reported, so the did_prior_action gate after it read Unknown and failed
// closed: 63 corpus "if you do" gates follow an untyped_effect, about half
// of them this shape.
//
// The cost is paid by payOptionalCost (paid_optional_cost_r178.go), the
// same payer the paid_optional_cost condition uses: printed mana from the
// floating pool, N life while more than N remains, a discard, a draw.
// Whatever the head holds is the trigger's own condition, already matched
// by the event; a head that carries a gate ("if ...", "unless ...") or a
// preceding action ("... then you may") is not this shape and is left
// alone.

// untypedOptionalCostClause splits "<head>, you may <cost>" and returns
// the cost text when the head is a bare trigger remnant and the cost is
// one payOptionalCost can pay.
func untypedOptionalCostClause(raw string) (string, bool) {
	low := strings.ToLower(strings.TrimSpace(raw))
	low = strings.TrimRight(low, ". ")
	i := strings.LastIndex(low, "you may ")
	if i < 0 {
		return "", false
	}
	head := strings.TrimSpace(low[:i])
	cost := strings.TrimSpace(low[i+len("you may "):])
	if head != "" {
		h, ok := strings.CutSuffix(head, ",")
		if !ok {
			return "", false
		}
		head = " " + strings.TrimSpace(h) + " "
		for _, bad := range []string{" if ", " unless ", " then ", " instead ", "\""} {
			if strings.Contains(head, bad) {
				return "", false
			}
		}
		if len(strings.Fields(head)) > 12 {
			return "", false
		}
	}
	if !optionalCostShapeKnown(cost) {
		return "", false
	}
	return cost, true
}

// optionalCostShapeKnown reports whether payOptionalCost understands the
// cost text (without paying anything).
func optionalCostShapeKnown(cost string) bool {
	switch {
	case rePayMana.MatchString(cost):
		m := rePayMana.FindStringSubmatch(cost)
		return !reHybridOrPhy.MatchString(reTwoColorHybrid.ReplaceAllString(m[1], "")) &&
			!strings.Contains(m[1], "{x}")
	case rePayLife.MatchString(cost), cost == "discard your hand",
		reDiscardN.MatchString(cost), reDrawN.MatchString(cost):
		return true
	}
	return false
}

// resolveUntypedOptionalCost pays the optional cost of an untyped_effect
// of this shape and reports whether it was paid. handled=false leaves the
// untyped_effect to the residual path.
func resolveUntypedOptionalCost(gs *GameState, src *Permanent, raw string) bool {
	cost, ok := untypedOptionalCostClause(raw)
	if !ok {
		return false
	}
	handled, took := payOptionalCost(gs, src, cost)
	if !handled {
		return false
	}
	if !took {
		gs.LogEvent(Event{
			Kind:    "optional_cost_declined",
			Seat:    controllerSeat(src),
			Source:  sourceName(src),
			Details: map[string]interface{}{"cost": cost},
		})
	}
	reportEffectOutcome(gs, took)
	return true
}

// untypedOptionalCostReports: an untyped_effect Sequence item of this
// shape reports its payment to the following "if you do".
func untypedOptionalCostReports(e *gameast.ModificationEffect) bool {
	if e == nil || e.ModKind != "untyped_effect" {
		return false
	}
	_, ok := untypedOptionalCostClause(modArgString(e.Args, 0))
	return ok
}
