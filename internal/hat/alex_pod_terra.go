package hat

const terraName = "Terra, Herald of Hope"

// terraPlan pilots Terra, Herald of Hope: keep the {2} for the creature she
// brings back when she connects. Sending her at whoever can't block her was
// measured too and didn't help.
type terraPlan struct{ NoPlan }

func (*terraPlan) ManaForCombat(gs *pgs, seat int) int {
	for _, p := range podUntapped(gs, seat) {
		if p.Card.DisplayName() == terraName && (!p.SummoningSick || gs.HasKeywordOf(p, "haste")) {
			return 2
		}
	}
	return 0
}
