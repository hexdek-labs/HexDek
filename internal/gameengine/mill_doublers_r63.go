package gameengine

import (
	"fmt"

	"github.com/hexdek/hexdek/internal/gameengine/per_card/specs"
)

// fireMillCountEvent dispatches the count replacements for one player's mill
// instruction. The statics are read from the battlefield at event formation
// so their active state and controller reflect the current game.
func fireMillCountEvent(gs *GameState, seat, count int, src *Permanent) *ReplEvent {
	ev := NewReplEvent("would_mill")
	ev.Source, ev.TargetSeat = src, seat
	ev.SetCount(count)
	if gs == nil || seat < 0 || seat >= len(gs.Seats) || count <= 0 {
		ev.Cancelled = true
		return ev
	}
	if s := gs.Seats[seat]; s == nil || s.Lost || s.LeftGame {
		ev.Cancelled = true
		return ev
	}
	for seatIdx, s := range gs.Seats {
		if s == nil || s.Lost || s.LeftGame {
			continue
		}
		for permIdx, p := range s.Battlefield {
			if p == nil || p.Card == nil || p.Controller == seat || p.PhasedOut || IsFaceDown(p) {
				continue
			}
			modifier, found := specs.MillCountReplacement(p.Card.DisplayName())
			if !found {
				continue
			}
			multiplier, additional := modifier.Multiplier, modifier.Additional
			if gs.HasLostAllAbilities(p) {
				continue
			}
			ev.localEffects = append(ev.localEffects, &ReplacementEffect{
				EventType:      ev.Type,
				HandlerID:      fmt.Sprintf("mill-count:%d:%d", seatIdx, permIdx),
				SourcePerm:     p,
				ControllerSeat: p.Controller,
				Timestamp:      p.Timestamp,
				Category:       CategoryOther,
				addsToCount:    additional != 0,
				Applies:        func(_ *GameState, event *ReplEvent) bool { return event.Count() > 0 },
				ApplyFn: func(_ *GameState, event *ReplEvent) {
					const maxInt = int(^uint(0) >> 1)
					n := event.Count()
					if n > (maxInt-additional)/multiplier {
						event.SetCount(maxInt)
						return
					}
					event.SetCount(n*multiplier + additional)
				},
			})
		}
	}
	return FireEvent(gs, ev)
}

// millForInstruction applies mill-count replacements for one player, then uses
// the normal zone-change path for each card.
func (gs *GameState) millForInstruction(seat, count int, src *Permanent) int {
	ev := fireMillCountEvent(gs, seat, count, src)
	if ev.Cancelled {
		return 0
	}
	milled := 0
	for i := 0; i < ev.Count(); i++ {
		if _, ok := gs.millOne(seat); !ok {
			break
		}
		milled++
	}
	return milled
}
