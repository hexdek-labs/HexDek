package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r12 g1102 T41 #1716-#1815: King of the Oathbreakers' phase-in
// triggers resolved inside its controller's untap step, before the untap
// action, so the "tapped" Spirit tokens were untapped, lost summoning
// sickness, and attacked that turn. Untap-step triggers wait until the
// untap step is over (CR 503.1a).
func TestKingOathbreakersR12_PhaseInTokensStayTappedAndSick(t *testing.T) {
	gs := newGame(t, 4)
	gs.Turn, gs.Active = 41, 0
	gs.Phase, gs.Step = "beginning", "untap"
	king := stampCreaturePT(addPerm(gs, 0, "King of the Oathbreakers", "legendary", "creature", "spirit", "noble"), 3, 3)
	withText(king, "whenever king of the oathbreakers or another spirit you control phases in, create a tapped 1/1 white spirit creature token with flying")
	spirit := stampCreaturePT(addPerm(gs, 0, "Clarion Spirit", "creature", "spirit"), 2, 2)
	gameengine.PhaseOut(gs, spirit)
	gameengine.UntapAll(gs, 0)
	gameengine.DrainStack(gs)
	var toks []*gameengine.Permanent
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() {
			toks = append(toks, p)
		}
	}
	if len(toks) != 1 {
		t.Fatalf("%d Spirit tokens after Clarion Spirit phased in, want 1", len(toks))
	}
	if !toks[0].Tapped {
		t.Fatal("the Spirit token was untapped by the untap step it was created in")
	}
	if !toks[0].SummoningSick {
		t.Fatal("the Spirit token is not summoning-sick on the turn it was created")
	}
}
