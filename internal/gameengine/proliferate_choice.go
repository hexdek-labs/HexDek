package gameengine

import (
	"maps"
	"slices"

	"github.com/hexdek/hexdek/internal/gameengine/counters"
)

// ProliferateCandidate is one permanent or player with eligible counters.
// Choosing the candidate adds one counter of every listed kind.
type ProliferateCandidate struct {
	Permanent    *Permanent
	Player       *Seat
	CounterTypes []string
}

// ProliferateChooser selects indexes into the list of eligible objects and
// players. An empty selection is legal. Individual counter kinds cannot be
// selected separately.
type ProliferateChooser interface {
	ChooseProliferate(*GameState, int, []ProliferateCandidate) []int
}

func resolveProliferate(gs *GameState, controller int) (int, error) {
	if SeatHasLeftGame(gs, controller) {
		return 0, nil
	}
	pilot, ok := gs.Seats[controller].Hat.(ProliferateChooser)
	if !ok {
		return Proliferate(gs, controller, BuildGreedyProliferateTargets(gs, controller))
	}
	legal := proliferateCandidates(gs)
	offered := slices.Clone(legal)
	for i := range offered {
		offered[i].CounterTypes = slices.Clone(legal[i].CounterTypes)
	}
	var targets []ProliferateTarget
	seen := make([]bool, len(legal))
	for _, index := range pilot.ChooseProliferate(gs, controller, offered) {
		if index < 0 || index >= len(legal) || seen[index] {
			continue
		}
		seen[index] = true
		candidate := legal[index]
		for _, kind := range candidate.CounterTypes {
			targets = append(targets, ProliferateTarget{
				Permanent: candidate.Permanent, Player: candidate.Player, CounterType: kind,
			})
		}
	}
	return Proliferate(gs, controller, targets)
}

func proliferateCandidates(gs *GameState) []ProliferateCandidate {
	var candidates []ProliferateCandidate
	for i, seat := range gs.Seats {
		if SeatHasLeftGame(gs, i) {
			continue
		}
		for _, permanent := range seat.Battlefield {
			if permanent == nil || permanent.PhasedOut {
				continue
			}
			var kinds []string
			for _, kind := range slices.Sorted(maps.Keys(permanent.Counters)) {
				if permanent.Counters[kind] > 0 && counters.IsProliferateEligibleType(kind) {
					kinds = append(kinds, kind)
				}
			}
			if len(kinds) != 0 {
				candidates = append(candidates, ProliferateCandidate{Permanent: permanent, CounterTypes: kinds})
			}
		}
		var kinds []string
		if seat.PoisonCounters > 0 {
			kinds = append(kinds, "poison")
		}
		if seat.Flags["rad_counters"] > 0 {
			kinds = append(kinds, "rad")
		}
		for _, stack := range seat.Counters {
			kind := counters.CanonicalName(stack.Type)
			if stack.Count > 0 && counters.IsProliferateEligibleType(kind) && !slices.Contains(kinds, kind) {
				kinds = append(kinds, kind)
			}
		}
		if len(kinds) != 0 {
			candidates = append(candidates, ProliferateCandidate{Player: seat, CounterTypes: kinds})
		}
	}
	return candidates
}
