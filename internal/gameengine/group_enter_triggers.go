package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// group_enter_triggers.go — "Whenever one or more artifacts / tokens /
// creatures you control enter, ..." (Ingenious Artillerist, Caretaker's
// Talent, Woodland Champion, Merry, Ingenious Smith, ...).
//
// These fired once per entering permanent with no event amount, so "deals
// that much damage" / "that many +1/+1 counters" read 0 (#1399: Ingenious
// Artillerist dealt nothing) and a payoff like "draw a card" fired once per
// token instead of once per group. The trigger is now held until the next
// time a player would receive priority (the same queue as
// leave_graveyard_triggers.go); permanents entering while it waits add to
// its count instead of triggering again (CR 603.2c: one event, one
// trigger).

// isGroupEnterTrigger reports whether t's condition is "whenever one or
// more ... enter".
func isGroupEnterTrigger(t *gameast.Triggered) bool {
	if t == nil {
		return false
	}
	head := etbTriggerHead(t.Raw)
	return strings.HasPrefix(head, "whenever one or more ") &&
		(strings.HasSuffix(head, " enter") || strings.HasSuffix(head, " enter the battlefield") ||
			strings.HasSuffix(head, " enter under your control"))
}

// accumulateHeldGroupEnter adds one to the count of src's waiting group
// trigger t, reporting whether there was one.
func accumulateHeldGroupEnter(gs *GameState, src *Permanent, t *gameast.Triggered) bool {
	found := false
	for _, item := range gs.heldGroupTriggers {
		if item != nil && item.Source == src && item.Trigger == t {
			item.HasEventCtx = true
			item.EventAmount++
			found = true
		}
	}
	return found
}
