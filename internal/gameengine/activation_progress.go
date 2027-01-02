package gameengine

// ActivationProgress is what an activation in a combo loop moves: the
// opponents' life, how many opponents are left, and the size of the
// activating player's board. The turn driver and the Hat use it to keep
// running a loop that is working (Walking Ballista pinging with Heliod's
// lifelink, Kiki-Jiki copying Zealous Conscripts, a sacrifice outlet with
// Zulaport Cutthroat).
type ActivationProgress struct {
	OppLife, OppsLeft, Board int
}

// ActivationProgressOf measures seatIdx's progress now.
func ActivationProgressOf(gs *GameState, seatIdx int) ActivationProgress {
	var p ActivationProgress
	if gs == nil {
		return p
	}
	for i, s := range gs.Seats {
		if s == nil {
			continue
		}
		if i == seatIdx {
			p.Board = len(s.Battlefield)
			continue
		}
		if s.Lost || s.LeftGame {
			continue
		}
		p.OppsLeft++
		if s.Life > 0 {
			p.OppLife += s.Life
		}
	}
	return p
}

// Beats: since before, an opponent lost life or left the game, or the
// board grew.
func (p ActivationProgress) Beats(before ActivationProgress) bool {
	return p.OppsLeft < before.OppsLeft || p.OppLife < before.OppLife || p.Board > before.Board
}
