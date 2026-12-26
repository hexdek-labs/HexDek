package gameengine

import (
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// defending_player_target.go — #1292 (Master of Diversion).
//
// "Whenever this creature attacks, tap target creature defending player
// controls": astload marks such a filter OpponentControls plus the extra
// "defending_player" (target_controller.go). Opponent-controlled is not
// enough in multiplayer, so target selection narrows it to the seat the
// attacker is attacking by adding "controller_seat:<n>", which
// matchesPermanent enforces.

const controllerSeatExtra = "controller_seat:"

// narrowToDefendingPlayer returns f restricted to the defending player's
// permanents when f asks for "defending player controls" and the
// attacking creature is known (the source, or the trigger's event object
// — "whenever equipped creature attacks").
func narrowToDefendingPlayer(gs *GameState, src *Permanent, f gameast.Filter) gameast.Filter {
	if filterHasExtra(f, astload.ThatPlayerControlsExtra) {
		if seat, ok := thatPlayerEventSeat(gs); ok {
			return withControllerSeat(f, seat)
		}
		return f
	}
	if !filterHasExtra(f, "defending_player") {
		return f
	}
	for _, e := range f.Extra {
		if strings.HasPrefix(e, controllerSeatExtra) {
			return f
		}
	}
	attacker := src
	if attacker == nil || !attacker.IsAttacking() {
		attacker = resolvingTriggerEventPerm(gs)
	}
	if attacker == nil || !attacker.IsAttacking() {
		return f
	}
	seat, ok := AttackerDefender(attacker)
	if !ok || seat < 0 {
		return f
	}
	out := f
	out.Extra = append(append([]string(nil), f.Extra...), controllerSeatExtra+strconv.Itoa(seat))
	return out
}

// withControllerSeat adds "controller_seat:<seat>" to f unless f already
// names a seat.
func withControllerSeat(f gameast.Filter, seat int) gameast.Filter {
	for _, e := range f.Extra {
		if strings.HasPrefix(e, controllerSeatExtra) {
			return f
		}
	}
	out := f
	out.Extra = append(append([]string(nil), f.Extra...), controllerSeatExtra+strconv.Itoa(seat))
	return out
}

// narrowToItemEventPlayer is the announcement-time half of the
// "target <noun> that player controls" narrowing: a triggered ability
// being put on the stack is not resolving yet, so its event player is
// read from the item itself (the player dealt the damage, the player
// whose upkeep it is). The event's object stands in when the trigger
// recorded no player (its controller).
func narrowToItemEventPlayer(item *StackItem, f gameast.Filter) gameast.Filter {
	if item == nil || !filterHasExtra(f, astload.ThatPlayerControlsExtra) {
		return f
	}
	switch {
	case item.HasEventCtx && item.EventSeat >= 0:
		return withControllerSeat(f, item.EventSeat)
	case item.EventPerm != nil:
		return withControllerSeat(f, item.EventPerm.Controller)
	}
	return f
}

// controllerSeatAllowed enforces a "controller_seat:<n>" extra.
func controllerSeatAllowed(f gameast.Filter, p *Permanent) bool {
	for _, e := range f.Extra {
		if rest, ok := strings.CutPrefix(e, controllerSeatExtra); ok {
			if n, err := strconv.Atoi(rest); err == nil && p.Controller != n {
				return false
			}
		}
	}
	return true
}
