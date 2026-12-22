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
	if picked, reason := hat.ChooseMysticalTutor(gs, 0, cards); picked != mill || reason != "mill_finish" {
		t.Fatal("pilot should choose the mill line when the board is safe")
	}
	threat := &gameengine.Card{Name: "Creature pressure", Types: []string{"creature"}, BasePower: 10, BaseToughness: 10}
	gs.Seats[1].Battlefield = []*gameengine.Permanent{{Card: threat, Controller: 1}}
	gs.InvalidateCharacteristicsCache()
	if picked, reason := hat.ChooseMysticalTutor(gs, 0, cards); picked != wipe || reason != "board_pressure" {
		t.Fatal("pilot should choose a wipe under creature pressure")
	}
	if picked, reason := hat.ChooseMysticalTutor(gs, 0, cards[:1]); picked != nil || reason != "" {
		t.Fatal("pilot should leave the choice to the tutor fallback when no policy preference matches")
	}
}
