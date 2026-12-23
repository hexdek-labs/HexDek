package gameengine

import "strings"

// resolveSwapPTTyped implements swap_pt_typed. "this creature's" / "~'s"
// switches the source; "target creature's" kills an opposing 0-power
// creature if there is one (it switches to 0 toughness), else switches the
// best of: your creature with toughness well above power (never one that
// would drop to 0 toughness) or an opposing creature whose power exceeds
// its toughness. Returns false when the wording is unknown.
func resolveSwapPTTyped(gs *GameState, src *Permanent) bool {
	if gs == nil || src == nil || src.Card == nil {
		return false
	}
	text := OracleTextLower(src.Card)
	switch {
	case strings.Contains(text, "switch this creature's power and toughness"),
		strings.Contains(text, "switch ~'s power and toughness"),
		strings.Contains(text, "switch "+strings.ToLower(src.Card.DisplayName())+"'s power and toughness"):
		registerPTSwitchUEOT(gs, src)
		return true
	case strings.Contains(text, "switch target creature's power and toughness"):
		seat := controllerSeat(src)
		var best *Permanent
		bestGain := 0
		for i, s := range gs.Seats {
			if s == nil {
				continue
			}
			for _, p := range s.Battlefield {
				if p == nil || !gs.IsCreatureOf(p) || !CanBeTargetedBy(gs, p, seat) {
					continue
				}
				pw, tg := gs.PowerOf(p), gs.ToughnessOf(p)
				var gain int
				if i == seat {
					// Own: more power, but never switch to 0 toughness.
					if pw < 1 {
						continue
					}
					gain = tg - pw
				} else if pw == 0 {
					gain = 100 + tg // a 0-power creature dies at 0 toughness
				} else {
					gain = pw - tg // less power
				}
				if gain > bestGain {
					best, bestGain = p, gain
				}
			}
		}
		if best != nil {
			registerPTSwitchUEOT(gs, best)
		}
		return true
	}
	return false
}
