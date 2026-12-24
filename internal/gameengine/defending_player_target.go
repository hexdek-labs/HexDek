package gameengine

import (
	"strconv"
	"strings"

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
