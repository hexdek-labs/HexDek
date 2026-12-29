package tournament

import (
	"sort"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// crewVehicles crews each Vehicle that can attack with creatures that can't
// attack themselves, or that are together weaker than the Vehicle.
func crewVehicles(gs *gameengine.GameState, seatIdx int) {
	seat := gs.Seats[seatIdx]
	for _, v := range append([]*gameengine.Permanent(nil), seat.Battlefield...) {
		if v == nil || !gameengine.IsVehicle(v) || v.IsCreature() || v.Tapped || v.PhasedOut || v.SummoningSick && !v.HasKeyword("haste") {
			continue
		}
		need, ok := gameengine.CrewCost(v.Card)
		if !ok {
			continue
		}
		var pool []*gameengine.Permanent
		for _, p := range seat.Battlefield {
			if p != nil && p != v && p.IsCreature() && !p.Tapped && !p.PhasedOut && p.Power() > 0 {
				pool = append(pool, p)
			}
		}
		idle := func(p *gameengine.Permanent) bool { return p.SummoningSick && !p.HasKeyword("haste") }
		sort.SliceStable(pool, func(i, j int) bool {
			if idle(pool[i]) != idle(pool[j]) {
				return idle(pool[i])
			}
			return pool[i].Power() < pool[j].Power()
		})
		var crew []*gameengine.Permanent
		total, lost := 0, 0
		for _, p := range pool {
			if total >= need {
				break
			}
			crew = append(crew, p)
			total += p.Power()
			if !idle(p) {
				lost += p.Power()
			}
		}
		if total >= need && lost < v.Card.BasePower {
			_ = gameengine.CrewVehicle(gs, seatIdx, v, crew)
		}
	}
}
