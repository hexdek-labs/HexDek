package gameengine

// end_the_turn.go — "End the turn." (CR 724.1).
//
// The turn driver (tournament/turn.go) already short-circuits to the
// cleanup step whenever gs.Flags["turn_ending_now"] is set (724.1d), and
// Sundial of the Infinite's per_card handler carried the rest of the
// procedure inline. Nothing else reached it: the AST `end_the_turn` kind
// (Sundial's own parse, Time Stop, Discontinuity, …) had no resolve case,
// the residual "end the turn" matcher only logged an event, and Obeka set
// an "end_turn_requested" flag nothing reads. EndTheTurn is the shared
// procedure.

// EndTheTurn performs CR 724.1 for the active turn: pending end-of-turn
// delayed triggers that would fire in the skipped steps are lost (724.1e),
// every object on the stack is exiled (724.1b — spells' cards go to their
// owner's exile; abilities simply cease), and the driver is told to skip
// straight to cleanup (724.1d). Until-end-of-turn effects still end in
// that cleanup step (they are a turn-based action, not a trigger).
func EndTheTurn(gs *GameState, seat int, src *Permanent) {
	if gs == nil {
		return
	}
	removed := 0
	var kept []*DelayedTrigger
	for _, dt := range gs.DelayedTriggers {
		if dt == nil {
			continue
		}
		if dt.TriggerAt == "end_of_turn" || dt.TriggerAt == "next_end_step" || dt.TriggerAt == "end_of_combat" {
			removed++
			continue
		}
		kept = append(kept, dt)
	}
	gs.DelayedTriggers = kept

	dropped := len(gs.Stack)
	for _, item := range gs.Stack {
		if item == nil || item.Card == nil || item.Source != nil || item.IsCopy {
			continue // abilities and copies cease to exist (724.1b)
		}
		owner := item.Card.Owner
		if owner < 0 || owner >= len(gs.Seats) || gs.Seats[owner] == nil {
			owner = item.Controller
		}
		if owner >= 0 && owner < len(gs.Seats) && gs.Seats[owner] != nil {
			MoveCard(gs, item.Card, owner, "stack", "exile", "end_the_turn")
		}
	}
	gs.Stack = nil

	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	gs.Flags["turn_ending_now"] = 1
	gs.LogEvent(Event{
		Kind:   "end_turn_now",
		Seat:   seat,
		Source: sourceName(src),
		Details: map[string]interface{}{
			"rule":                  "724.1",
			"delayed_triggers_lost": removed,
			"stack_items_exiled":    dropped,
		},
	})
}
