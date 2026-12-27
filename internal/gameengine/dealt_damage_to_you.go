package gameengine

import (
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// dealt_damage_to_you.go — "destroy target creature that dealt damage to
// you this turn" (Giltspire Avenger, Spear of Heliod, Otherworldly Escort,
// Reciprocate, Retaliate).
//
// The export dropped the qualifier, leaving "target creature": Giltspire
// Avenger tapped in its controller's upkeep to destroy whatever creature
// it liked, nine times in one game (tape r19 g1801), and again in r20.
// astload marks the filter (astload.DealtDamageToYouExtra). The engine
// records, on each permanent that deals damage to a player, which player
// it was this turn; target selection binds "you" to the ability's
// controller ("damaged_seat:<n>") and matchesPermanent enforces it. An
// unbound filter matches nothing: the restriction never fails open.

const damagedSeatExtra = "damaged_seat:"

func dealtDamageToSeatFlag(seat int) string { return "dealt_damage_to_seat_" + strconv.Itoa(seat) }

// recordDealtDamageToPlayer notes that src dealt damage to seat this turn.
func recordDealtDamageToPlayer(src *Permanent, seat int) {
	if src == nil || seat < 0 {
		return
	}
	if src.Flags == nil {
		src.Flags = map[string]int{}
	}
	src.Flags[dealtDamageToSeatFlag(seat)] = 1
}

// clearDealtDamageToPlayerFlags ends "this turn" for every permanent.
func clearDealtDamageToPlayerFlags(gs *GameState) {
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range s.Battlefield {
			if p == nil || p.Flags == nil {
				continue
			}
			for k := range p.Flags {
				if strings.HasPrefix(k, "dealt_damage_to_seat_") {
					delete(p.Flags, k)
				}
			}
		}
	}
}

// bindDealtDamageToYou binds "you" in a dealt-damage-to-you filter to seat.
func bindDealtDamageToYou(f gameast.Filter, seat int) gameast.Filter {
	if !filterHasExtra(f, astload.DealtDamageToYouExtra) || seat < 0 {
		return f
	}
	for _, e := range f.Extra {
		if strings.HasPrefix(e, damagedSeatExtra) {
			return f
		}
	}
	out := f
	out.Extra = append(append([]string(nil), f.Extra...), damagedSeatExtra+strconv.Itoa(seat))
	return out
}

// dealtDamageToYouAllowed enforces the restriction in matchesPermanent.
func dealtDamageToYouAllowed(f gameast.Filter, p *Permanent) bool {
	if !filterHasExtra(f, astload.DealtDamageToYouExtra) {
		return true
	}
	for _, e := range f.Extra {
		if rest, ok := strings.CutPrefix(e, damagedSeatExtra); ok {
			n, err := strconv.Atoi(rest)
			return err == nil && p != nil && p.Flags != nil && p.Flags[dealtDamageToSeatFlag(n)] > 0
		}
	}
	return false
}
