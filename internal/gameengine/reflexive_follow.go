package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// reflexive_follow.go — reflexive "when you do" triggered abilities.
//
// CR 603.12: a reflexive triggered ability "has no trigger condition and
// is created by an effect. It triggers once as a result of performing a
// particular action during the resolution of the effect that created it."
//
// The parser emits the reflexive half as its own Triggered node with event
// "when_you_do", directly after the ability whose resolution creates it:
//
//	Terra, Herald of Hope:  Triggered{combat_damage_player, Optional(pay_mana_typed 2)}
//	                        Triggered{when_you_do, Reanimate ...}
//
// Nothing ever fired a "when_you_do" event (its alias pointed at an event
// no code emits), so all 230 corpus reflexive triggers were dead, and the
// "you may pay {N}" half they hang off was itself an unhandled kind.
//
// After a triggered ability resolves, fireReflexiveFollower looks for the
// adjacent when_you_do node and puts it on the stack iff the parent effect
// reported success through the did_prior_action outcome channel
// (prior_action_r179.go). An unreporting parent is Unknown and the
// follower does not fire — fail closed, the same rule the "if you do"
// gate uses.

func clearEffectOutcome(gs *GameState) {
	if gs == nil {
		return
	}
	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	gs.Flags[flagEffectOutcome] = int(PriorActionUnknown)
}

func fireReflexiveFollower(gs *GameState, item *StackItem) {
	if gs == nil || item == nil || item.Trigger == nil || item.Source == nil ||
		item.Source.Card == nil || item.Source.Card.AST == nil {
		return
	}
	if gs.Flags == nil || PriorActionOutcome(gs.Flags[flagEffectOutcome]) != PriorActionSucceeded {
		return
	}
	abs := item.Source.Card.AST.Abilities
	for i, ab := range abs {
		if ab != gameast.Ability(item.Trigger) {
			continue
		}
		if i+1 >= len(abs) {
			return
		}
		next, ok := abs[i+1].(*gameast.Triggered)
		if !ok || next == nil || next.Effect == nil || !strings.EqualFold(next.Trigger.Event, "when_you_do") {
			return
		}
		gs.LogEvent(Event{
			Kind:   "reflexive_trigger",
			Seat:   item.Source.Controller,
			Source: sourceName(item.Source),
			Details: map[string]interface{}{
				"raw":  next.Raw,
				"rule": "603.12",
			},
		})
		follower := PushTriggeredAbilityNode(gs, item.Source, next)
		// "You may pay {X}. When you do, …X…": the follower resolves with
		// the X that was paid (ResolveStackTop stamps gs.Flags["x"] from
		// the item's ChosenX).
		if x, ok := gs.Flags[flagReflexiveX]; ok {
			if follower != nil {
				follower.ChosenX = x
			}
			delete(gs.Flags, flagReflexiveX)
		}
		return
	}
}

// resolvePayManaTyped is "you may pay {N}" (pay_mana_typed). The greedy
// policy pays whenever the pool can; the outcome feeds the reflexive
// "when you do" follower and the "if you do" gate.
func resolvePayManaTyped(gs *GameState, src *Permanent, e *gameast.ModificationEffect) {
	seat := controllerSeat(src)
	n := modArgInt(e.Args, 0)
	paid := false
	if seat >= 0 && seat < len(gs.Seats) && gs.Seats[seat] != nil && n > 0 {
		paid = PayGenericCost(gs, gs.Seats[seat], n, "activated", "may_pay", sourceName(src))
	}
	gs.LogEvent(Event{
		Kind:    "may_pay",
		Seat:    seat,
		Source:  sourceName(src),
		Amount:  n,
		Details: map[string]interface{}{"paid": paid},
	})
	reportEffectOutcome(gs, paid)
}

// resolveEnergyPay is "you may pay {E}{E}…" (energy_pay): pays when the
// controller has enough energy.
func resolveEnergyPay(gs *GameState, src *Permanent, e *gameast.ModificationEffect) {
	seat := controllerSeat(src)
	n := strings.Count(strings.ToLower(modArgString(e.Args, 0)), "{e}")
	paid := n > 0 && GetEnergy(gs, seat) >= n && PayEnergy(gs, seat, n)
	reportEffectOutcome(gs, paid)
}

// flagReflexiveX carries the X paid by may_pay_amount to its reflexive
// follower.
const flagReflexiveX = "_reflexive_x"

// resolveMayPayAmount is "you may pay {X}" (may_pay_amount). Policy: pay
// what the pool holds beyond the cheapest nonland spell still in hand, so
// the payment never strands the next cast (Wildborn Preserver triggers on
// every creature that enters). The follower ("when you do, …X…") reads
// that X; paying 0 is not "doing it".
func resolveMayPayAmount(gs *GameState, src *Permanent) {
	seat := controllerSeat(src)
	x := 0
	if seat >= 0 && seat < len(gs.Seats) && gs.Seats[seat] != nil {
		s := gs.Seats[seat]
		x = EnsureTypedPool(s).Total()
		reserve := -1
		for _, c := range s.Hand {
			if c == nil || cardHasType(c, "land") {
				continue
			}
			if mv := ManaCostOf(c); mv <= x && (reserve < 0 || mv < reserve) {
				reserve = mv
			}
		}
		if reserve > 0 {
			x -= reserve
		}
		if x > 0 && !PayGenericCost(gs, s, x, "activated", "may_pay_x", sourceName(src)) {
			x = 0
		}
	}
	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	if x > 0 {
		gs.Flags[flagReflexiveX] = x
	}
	gs.LogEvent(Event{
		Kind:   "may_pay",
		Seat:   seat,
		Source: sourceName(src),
		Amount: x,
		Details: map[string]interface{}{"x": x},
	})
	reportEffectOutcome(gs, x > 0)
}

// tokensCreatedTally measures "tokens were made" for the create-token
// outcome report: tokens counted this turn plus tokens on the battlefield
// (the token-copy path doesn't bump the turn tally).
func tokensCreatedTally(gs *GameState) int {
	if gs == nil {
		return 0
	}
	n := 0
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		n += s.Turn.TokensCreated
		for _, p := range s.Battlefield {
			if p != nil && p.IsToken() {
				n++
			}
		}
	}
	return n
}
