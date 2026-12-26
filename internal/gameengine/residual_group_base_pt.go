package gameengine

import (
	"regexp"
	"strconv"
	"strings"
)

// residual_group_base_pt.go — "Wraiths you control have base power and
// toughness 9/9 until end of turn" (Lord of the Nazgûl's rider; tape r12
// g1106 #1652 logged it as untyped_effect and the Wraith tokens kept
// hitting for 3) and "creatures you control have base power and toughness
// 3/3 until end of turn". The affected set is fixed as the effect resolves
// (CR 611.2c): each matching creature gets a layer 7b set until end of
// turn.

var reGroupBasePT = regexp.MustCompile(`^([a-z]+) you control have base power and toughness (\d+)/(\d+) until end of turn\.?$`)

func resolveGroupBasePTResidual(gs *GameState, src *Permanent, raw string) bool {
	m := reGroupBasePT.FindStringSubmatch(strings.TrimSpace(strings.ToLower(raw)))
	if m == nil || gs == nil {
		return false
	}
	seat := controllerSeat(src)
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	pred, ok := nounToPermPredicate(m[1])
	if !ok {
		return false
	}
	p, _ := strconv.Atoi(m[2])
	t, _ := strconv.Atoi(m[3])
	name := sourceName(src)
	n := 0
	for _, q := range gs.Seats[seat].Battlefield {
		if q == nil || q.PhasedOut || !q.IsCreature() || !pred(q) {
			continue
		}
		RegisterSetPT(gs, q, p, t, DurationEndOfTurn, name, "group_base_pt")
		n++
	}
	gs.InvalidateCharacteristicsCache()
	gs.LogEvent(Event{
		Kind: "set_base_pt", Seat: seat, Source: name, Amount: n,
		Details: map[string]interface{}{"power": p, "toughness": t, "group": m[1], "duration": DurationEndOfTurn},
	})
	return true
}
