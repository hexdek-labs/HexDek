package gameengine

import "strings"

// residual_untap_lands_attack_power.go — "Whenever you attack with one or
// more creatures, untap up to X lands, where X is the greatest power among
// those creatures." (Shriekwood Devourer; tape r13 g1206 #693: the trigger
// resolved as parsed_effect_residual and no land untapped.)
//
// "Those creatures" are the attackers just declared: at resolution (still
// in the declare-attackers step) the controller's creatures marked
// attacking. Up to X of the controller's tapped lands untap; "up to" never
// hurts here, so the controller untaps as many as it can.

const untapLandsAttackPower = "untap up to x lands, where x is the greatest power among those creatures"

func resolveUntapLandsAttackPower(gs *GameState, src *Permanent, raw string) bool {
	if strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), ".") != untapLandsAttackPower {
		return false
	}
	seat := controllerSeat(src)
	if gs == nil || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return true
	}
	x := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.IsAttacking() && gs.IsCreatureOf(p) {
			if pw := p.Power(); pw > x {
				x = pw
			}
		}
	}
	untapped := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if untapped >= x {
			break
		}
		if p != nil && p.IsLand() && p.Tapped && UntapPermanent(gs, p, sourceName(src)) {
			untapped++
		}
	}
	gs.LogEvent(Event{Kind: "untap_lands", Seat: seat, Source: sourceName(src), Amount: untapped,
		Details: map[string]interface{}{"x": x}})
	return true
}
