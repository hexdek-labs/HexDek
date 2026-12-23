package hat

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestMothmanBlackMarketAudit_PrefersOneLifeModeNearLethal(t *testing.T) {
	gs := gameengine.NewGameStateSeeded(4, 265102, nil)
	gs.Seats[0].CommanderNames = []string{"The Wise Mothman"}
	pilot := &YggdrasilHat{}
	for _, tc := range []struct {
		life int
		want string
	}{
		{2, "conserve_life"},
		{1, "all_modes_lethal"},
	} {
		gs.Seats[0].Life = tc.life
		modes, reason := pilot.ChooseBlackMarketModes(gs, 0)
		if len(modes) != 1 || modes[0] != "treasure" || reason != tc.want {
			t.Fatalf("life %d: picked %v (%s), want treasure (%s)", tc.life, modes, reason, tc.want)
		}
	}
}
