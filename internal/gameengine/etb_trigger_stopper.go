package gameengine

import "github.com/hexdek/hexdek/internal/gameast"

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

// permSuppressesCreatureETBTriggers reports whether p carries the static.
func permSuppressesCreatureETBTriggers(p *Permanent) bool {
	if p == nil || p.Card == nil || p.Card.AST == nil {
		return false
	}
	for _, ab := range p.Card.AST.Abilities {
		if st, ok := ab.(*gameast.Static); ok && st.Modification != nil && st.Modification.ModKind == "suppress_etb_triggers" {
			return true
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
