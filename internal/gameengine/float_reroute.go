package gameengine

// float_reroute.go — tape r18: a commander the seat had the mana for was
// refused with "insufficient colored mana".
//
// The pilot floats its whole mana base (tapAllManaSources), choosing each
// source's colour one at a time from the pips its hand and command zone
// want. Two choices went wrong:
//
//   - A mana ability's {1} (a filter land's, a Signet's) was paid with
//     whatever colour came first, so Viridescent Bog and Mossfire Valley
//     both ate Coram's {B} (g1701) and Simic Signet ate Gimbal's only {R}
//     (g1706). debitAbilityGenericPip pays it with the colour that costs
//     least: colourless, then a colour the ability adds back, then the
//     colour with the most to spare, and "any" last.
//   - A dual-colour source picked the colour the whole hand wanted most,
//     so Battlefield Forge and Spire of Industry both made {W} for
//     Austere Command and Ragost ({R}{W}) could not be cast (g1702).
//     When a spell's coloured pips can't be paid from the float, the cast
//     path re-taps unspent speculative land taps for other colours they
//     can make, along augmenting paths (a land moved from a spare colour
//     to a missing one, or a chain of lands each moving one step), which
//     is a maximum matching of those lands to the missing pips. Re-tapping
//     a land whose float is unspent is the same game state as having
//     tapped it for the other colour in the first place
//     (mana_speculative_float.go).

// debitAbilityGenericPip pays one generic mana of a mana ability's cost
// from p, choosing the colour that costs the seat least; refund are the
// colours the ability adds. Returns the bucket paid ("" when the pool is
// empty).
func debitAbilityGenericPip(seat *Seat, p *ColoredManaPool, refund []string) string {
	if p == nil {
		return ""
	}
	if p.C > 0 {
		p.C--
		return "C"
	}
	want := seatManaWant(seat)
	have := filterFloating(p)
	best, bestScore := "", -1<<30
	for _, c := range []string{"W", "U", "B", "R", "G"} {
		s := filterSlot[c]
		if have[s] <= 0 {
			continue
		}
		score := have[s] - want[s]
		for _, r := range refund {
			if r == c {
				// Paying with a colour the ability adds back leaves
				// that colour where it was.
				score += 1 << 10
			}
		}
		if score > bestScore {
			best, bestScore = c, score
		}
	}
	if best != "" {
		return PayColoredPip(p, best, "")
	}
	return debitGenericPip(p, "")
}

// floatRerouteLand is an unspent speculative tap of a land for exactly
// one mana of one colour (slot 0-5 = W U B R G C).
type floatRerouteLand struct {
	land *Permanent
	slot int
	can  [6]bool
}

var rerouteColors = [6]string{"W", "U", "B", "R", "G", "C"}

func floatRerouteLands(gs *GameState, seat *Seat) []floatRerouteLand {
	var out []floatRerouteLand
	for _, p := range seat.Battlefield {
		if p == nil || !p.Tapped || p.Controller != seat.Idx || !p.IsLand() || p.Flags == nil ||
			p.Flags[flagFilterPaid] != 0 || p.Flags[speculativeTapFlagKeys[6]] != 0 {
			continue
		}
		slot, n := -1, 0
		for i := 0; i < 6; i++ {
			if v := p.Flags[speculativeTapFlagKeys[i]]; v > 0 {
				slot, n = i, n+v
			}
		}
		if n != 1 || IsMultiManaLand(p.Card) {
			continue
		}
		r := floatRerouteLand{land: p, slot: slot}
		alt := 0
		for i, c := range rerouteColors {
			if i != slot && landCanProduceColorOn(gs, p, c) {
				r.can[i] = true
				alt++
			}
		}
		if alt > 0 {
			out = append(out, r)
		}
	}
	return out
}

// planFloatReroute returns the re-taps (land, new colour) that let the
// pool pay costString's coloured pips, or ok=false when no re-tapping of
// the seat's unspent speculative land taps can.
func planFloatReroute(gs *GameState, seat *Seat, costString string) (moves []floatRerouteMove, ok bool) {
	pool := EnsureTypedPool(seat)
	if CanSupplyColoredPipsForCost(pool, costString) {
		return nil, true
	}
	lands := floatRerouteLands(gs, seat)
	if len(lands) == 0 {
		return nil, false
	}
	req := ParseCostRequirements(costString)
	var need [6]int
	for s := 0; s < 6; s++ {
		need[s] = req.Pure[s] - req.Soft[s]
	}
	sim := *pool
	sim.Restricted = nil
	have := func() [6]int { return [6]int{sim.W, sim.U, sim.B, sim.R, sim.G, sim.C} }
	bump := func(slot, d int) {
		switch slot {
		case 0:
			sim.W += d
		case 1:
			sim.U += d
		case 2:
			sim.B += d
		case 3:
			sim.R += d
		case 4:
			sim.G += d
		case 5:
			sim.C += d
		}
	}
	cur := make([]int, len(lands))
	for i, l := range lands {
		cur[i] = l.slot
	}
	// Each augmentation adds one mana of a missing colour, so this runs at
	// most once per pip.
	for iter := 0; iter <= len(lands) && !CanSupplyColoredPipsForCost(&sim, costString); iter++ {
		h := have()
		// BFS over colours from every colour with mana to spare to a
		// colour still short; an edge x->z is a land floating x that can
		// make z.
		prevLand := [6]int{-1, -1, -1, -1, -1, -1}
		prevSlot := [6]int{-1, -1, -1, -1, -1, -1}
		seen := [6]bool{}
		var queue []int
		for s := 0; s < 6; s++ {
			if h[s] > need[s] {
				seen[s] = true
				queue = append(queue, s)
			}
		}
		target := -1
		for len(queue) > 0 && target < 0 {
			x := queue[0]
			queue = queue[1:]
			for li, l := range lands {
				if cur[li] != x {
					continue
				}
				for z := 0; z < 6; z++ {
					if !(l.can[z] || z == l.slot) || z == x || seen[z] {
						continue
					}
					seen[z] = true
					prevLand[z], prevSlot[z] = li, x
					if h[z] < need[z] {
						target = z
						break
					}
					queue = append(queue, z)
				}
				if target >= 0 {
					break
				}
			}
		}
		if target < 0 {
			return nil, false
		}
		// Walk back from the short colour to a spare one, moving each land
		// on the path one step (start colours have no predecessor).
		for z := target; prevLand[z] >= 0; z = prevSlot[z] {
			li := prevLand[z]
			bump(cur[li], -1)
			bump(z, 1)
			cur[li] = z
		}
	}
	if !CanSupplyColoredPipsForCost(&sim, costString) {
		return nil, false
	}
	for i, l := range lands {
		if cur[i] != l.slot {
			moves = append(moves, floatRerouteMove{land: l.land, from: l.slot, to: cur[i]})
		}
	}
	return moves, true
}

type floatRerouteMove struct {
	land     *Permanent
	from, to int
}

// CanRerouteFloatFor reports whether the seat's floating mana pays
// costString's coloured pips, counting re-taps of its unspent speculative
// land taps for other colours those lands can make.
func CanRerouteFloatFor(gs *GameState, seat *Seat, costString string) bool {
	if gs == nil || seat == nil {
		return false
	}
	_, ok := planFloatReroute(gs, seat, costString)
	return ok
}

// RerouteFloatFor re-taps the seat's unspent speculative land taps so its
// floating mana pays costString's coloured pips, when it can. Returns
// whether the pool now pays them.
func RerouteFloatFor(gs *GameState, seat *Seat, costString string) bool {
	if gs == nil || seat == nil {
		return false
	}
	moves, ok := planFloatReroute(gs, seat, costString)
	if !ok {
		return false
	}
	pool := EnsureTypedPool(seat)
	for _, m := range moves {
		l := m.land
		// Undo the float (the same state as never having tapped it),
		// then tap it for the colour the spell needs.
		switch m.from {
		case 0:
			pool.W--
		case 1:
			pool.U--
		case 2:
			pool.B--
		case 3:
			pool.R--
		case 4:
			pool.G--
		case 5:
			pool.C--
		}
		seat.ManaPool = pool.Total()
		// The re-tap below adds the mana back (AddMana credits it to any
		// open legality window); note the removal so the window's
		// pool delta still reads only the spell's cost.
		gs.Legality.NoteManaSpend(seat.Idx, 1)
		clearSpeculativeTap(l)
		settlePendingTapPain(gs, seat, l, false)
		l.Tapped = false
		color := rerouteColors[m.to]
		if !SpeculativeManaTap(gs, seat, l, func() bool { return TapLandForColor(gs, seat, l, color) }) {
			// Can't happen for a colour the planner checked; leave the
			// land untapped rather than invent mana.
			continue
		}
		gs.LogEvent(Event{
			Kind:   "mana_rerouted",
			Seat:   seat.Idx,
			Source: l.Card.DisplayName(),
			Amount: 1,
			Details: map[string]interface{}{
				"from": rerouteColors[m.from],
				"to":   color,
			},
		})
	}
	return CanSupplyColoredPipsForCost(EnsureTypedPool(seat), costString)
}
