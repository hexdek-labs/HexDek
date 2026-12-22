package gameengine

type responseManaAttempt struct {
	Source  string `json:"source"`
	Pips    int `json:"pips"`
	Applied bool `json:"applied"`
}

type responseManaTrace struct {
	before   ColoredManaPool
	attempts []responseManaAttempt
}

func (trace *responseManaTrace) record(source string, pips int, applied bool) {
	trace.attempts = append(trace.attempts, responseManaAttempt{Source: source, Pips: pips, Applied: applied})
}

func responseManaSourceNames(seat *Seat) []string {
	names := []string{}
	for _, permanent := range seat.Battlefield {
		if permanent == nil || permanent.Card == nil || permanent.Tapped || permanent.PhasedOut {
			continue
		}
		if permanent.IsLand() || (IsArtifactOnly(permanent) && !ArtifactHasDestructiveCost(permanent)) ||
			(permanent.IsCreature() && !permanent.SummoningSick) {
			names = append(names, permanent.Card.DisplayName())
		}
	}
	return names
}
