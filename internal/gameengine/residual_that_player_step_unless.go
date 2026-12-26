package gameengine

import (
	"regexp"
	"strings"
)

// residual_that_player_step_unless.go — "At the beginning of each
// player's end step, this creature deals 4 damage to that player unless
// they control a commander" (Crimson Honor Guard), Furnace Punisher,
// Skullcage and Antagonism. The "unless <condition>" rider kept the
// sentence out of the "that player" residual shapes, so the triggers did
// nothing. The condition is read for the trigger's event player; when it
// holds the effect is skipped, otherwise the effect runs. Payment riders
// ("unless they pay {1} for each vortex counter", "unless they sacrifice a
// creature") are a choice of that player and are not handled here.

var reThatPlayerStepUnless = regexp.MustCompile(`^(.+?) unless (?:they|that player) (.+)$`)

var (
	tpuCommander   = regexp.MustCompile(`^controls? (?:a|their) commander$`)
	tpuBasicLands  = regexp.MustCompile(`^controls? (\w+) or more basic lands$`)
	tpuExactlyHand = regexp.MustCompile(`^ha(?:ve|s) exactly (\w+) or exactly (\w+) cards in hand$`)
	tpuOppDamaged  = regexp.MustCompile(`^one of their opponents was dealt damage this turn$`)
)

// thatPlayerUnlessCondition evaluates an "unless" clause (subject already
// stripped) for seat.
func thatPlayerUnlessCondition(gs *GameState, seat int, cond string) (holds, decided bool) {
	s := gs.Seats[seat]
	switch {
	case tpuCommander.MatchString(cond):
		return ControlsCommander(gs, seat), true
	case tpuBasicLands.MatchString(cond):
		n, ok := tpcCount(tpuBasicLands.FindStringSubmatch(cond)[1])
		if !ok {
			return false, false
		}
		c := 0
		for _, p := range s.Battlefield {
			if p != nil && !p.PhasedOut && p.IsLand() && p.Card != nil && cardHasType(p.Card, "basic") {
				c++
			}
		}
		return c >= n, true
	case tpuExactlyHand.MatchString(cond):
		m := tpuExactlyHand.FindStringSubmatch(cond)
		a, ok1 := tpcCount(m[1])
		b, ok2 := tpcCount(m[2])
		if !ok1 || !ok2 {
			return false, false
		}
		h := len(s.Hand)
		return h == a || h == b, true
	case tpuOppDamaged.MatchString(cond):
		for i, o := range gs.Seats {
			if i != seat && o != nil && o.Turn.DamageReceived > 0 {
				return true, true
			}
		}
		return false, true
	}
	return false, false
}

func resolveThatPlayerStepUnlessResidual(gs *GameState, src *Permanent, raw string) bool {
	if gs == nil || src == nil {
		return false
	}
	low := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), ".")
	m := reThatPlayerStepUnless.FindStringSubmatch(low)
	if m == nil {
		return false
	}
	seat, ok := thatPlayerEventSeat(gs)
	if !ok {
		return false
	}
	holds, decided := thatPlayerUnlessCondition(gs, seat, m[2])
	if !decided {
		return false
	}
	gs.LogEvent(Event{
		Kind:   "unless_condition",
		Seat:   seat,
		Source: sourceName(src),
		Details: map[string]interface{}{
			"condition": m[2],
			"holds":     holds,
		},
	})
	if holds {
		return true
	}
	return resolveResidualByText(gs, src, m[1])
}
