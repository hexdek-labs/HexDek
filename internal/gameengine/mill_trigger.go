package gameengine

import "github.com/hexdek/hexdek/internal/gameast"

const millTriggerSeatKey = "mill_trigger_seat"

// PushPlayerMillTrigger queues a mill instruction for the player named by
// its trigger event without asking the controller to choose a target.
func PushPlayerMillTrigger(gs *GameState, src *Permanent, seat, count int) *StackItem {
	if gs == nil || seat < 0 || seat >= len(gs.Seats) || count <= 0 {
		return nil
	}
	effect := &gameast.Mill{Count: *gameast.NumInt(count)}
	return pushTriggeredAbility(gs, src, effect, nil, nil, map[string]interface{}{millTriggerSeatKey: seat})
}
