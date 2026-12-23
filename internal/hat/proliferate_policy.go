package hat

import (
	"slices"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// ChooseProliferate uses the usual greedy preferences on the whole object
// or player being chosen. The engine applies all of its eligible counters.
func (h *YggdrasilHat) ChooseProliferate(_ *gameengine.GameState, seat int, legal []gameengine.ProliferateCandidate) []int {
	var chosen []int
	for i, candidate := range legal {
		if permanent := candidate.Permanent; permanent != nil {
			if permanent.Controller == seat || !slices.Contains(candidate.CounterTypes, "+1/+1") {
				chosen = append(chosen, i)
			}
			continue
		}
		if candidate.Player.Idx != seat &&
			(slices.Contains(candidate.CounterTypes, "poison") || slices.Contains(candidate.CounterTypes, "rad")) {
			chosen = append(chosen, i)
		}
	}
	return chosen
}
