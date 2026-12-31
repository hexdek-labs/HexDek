package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// etb_trigger_stopper.go — "Creatures entering don't cause abilities to
// trigger." (Torpor Orb, Hushwing Gryff, Tocatli Honor Guard; exported as
// Static{suppress_etb_triggers}, which nothing read.)
//
// Every trigger caused by a permanent entering — its own "when this enters"
// and other permanents' "whenever a creature enters" — asks the
// would_fire_etb_trigger replacement chain how many times it fires (that is
// where Panharmonicon adds one). The stopper cancels that event when the
// entering permanent is a creature, so the trigger does not fire at all and
// there is nothing for Panharmonicon to repeat. With no entering permanent
// known (the caller passed none) it does not apply.

// permSuppressesCreatureETBTriggers reports whether p carries the static
// (or Hushbringer's "creatures entering or dying ...", see below).
func permSuppressesCreatureETBTriggers(p *Permanent) bool {
	etb, _ := permTriggerStopperKinds(p)
	return etb
}

// hushbringerStopperKey is how the export writes Hushbringer's "Creatures
// entering or dying don't cause abilities to trigger": a custom static
// with this key (a per-card placeholder in the AST).
const hushbringerStopperKey = "hushbringer_creature_etb_die_no_trigger"

// permTriggerStopperKinds reports whether p's statics stop creatures'
// entering (etb) and/or dying (dies) from causing abilities to trigger.
func permTriggerStopperKinds(p *Permanent) (etb, dies bool) {
	if p == nil || p.Card == nil || p.Card.AST == nil {
		return false, false
	}
	for _, ab := range p.Card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil {
			continue
		}
		switch st.Modification.ModKind {
		case "suppress_etb_triggers":
			etb = true
		case "custom":
			if key, _ := firstArgString(st.Modification.Args); key == hushbringerStopperKey {
				etb, dies = true, true
			}
		}
		if strings.Contains(strings.ToLower(st.Raw), "entering or dying don't cause abilities to trigger") {
			etb, dies = true, true
		}
	}
	return etb, dies
}

func firstArgString(args []interface{}) (string, bool) {
	if len(args) == 0 {
		return "", false
	}
	s, ok := args[0].(string)
	return s, ok
}

// creatureDyingTriggersStopped: a creature dying causes no abilities to
// trigger while a permanent with Hushbringer's static is on the
// battlefield. p is the creature that died.
func creatureDyingTriggersStopped(gs *GameState, p *Permanent, card *Card) bool {
	if gs == nil {
		return false
	}
	isCreature := (p != nil && p.IsCreature()) || (card != nil && cardHasType(card, "creature"))
	if !isCreature {
		return false
	}
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, q := range s.Battlefield {
			if q == nil || q.PhasedOut {
				continue
			}
			if _, dies := permTriggerStopperKinds(q); dies {
				return true
			}
		}
	}
	return false
}

func registerETBTriggerStopper(gs *GameState, p *Permanent) {
	if gs == nil || !permSuppressesCreatureETBTriggers(p) {
		return
	}
	gs.RegisterReplacement(&ReplacementEffect{
		EventType:      "would_fire_etb_trigger",
		HandlerID:      handlerKey(p.Card.DisplayName(), "etb_stop", p),
		SourcePerm:     p,
		ControllerSeat: p.Controller,
		Timestamp:      p.Timestamp,
		Category:       CategoryOther,
		Applies: func(gs *GameState, ev *ReplEvent) bool {
			return ev.TargetPerm != nil && gs.IsCreatureOf(ev.TargetPerm)
		},
		ApplyFn: func(gs *GameState, ev *ReplEvent) {
			ev.Cancelled = true
			ev.SetCount(0)
			gs.LogEvent(Event{
				Kind: "replacement_applied", Seat: p.Controller,
				Source: p.Card.DisplayName(),
				Details: map[string]interface{}{
					"effect":   "creature_etb_trigger_suppressed",
					"entering": ev.TargetPerm.Card.DisplayName(),
				},
			})
		},
	})
}
