package hat

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestMothmanPilotAudit_MysticalTutorChoosesWipeOrMill(t *testing.T) {
	gs := gameengine.NewGameStateSeeded(2, 154101, nil)
	gs.Seats[0].CommanderNames = []string{"The Wise Mothman"}
	wipe := &gameengine.Card{Name: "Nuclear Fallout"}
	mill := &gameengine.Card{Name: "Maddening Cacophony"}
	cards := []*gameengine.Card{{Name: "Brainstorm"}, wipe, mill}
	hat := &YggdrasilHat{}
	if picked := hat.ChooseMysticalTutor(gs, 0, cards); picked != mill {
		t.Fatal("pilot should choose the mill line when the board is safe")
	}
	threat := &gameengine.Card{Name: "Creature pressure", Types: []string{"creature"}, BasePower: 10, BaseToughness: 10}
	gs.Seats[1].Battlefield = []*gameengine.Permanent{{Card: threat, Controller: 1}}
	gs.InvalidateCharacteristicsCache()
	if picked := hat.ChooseMysticalTutor(gs, 0, cards); picked != wipe {
		t.Fatal("pilot should choose a wipe under creature pressure")
	}
}
