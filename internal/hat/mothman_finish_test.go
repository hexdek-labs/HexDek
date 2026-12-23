package hat

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestMothmanPilotAudit_UsesBloodchiefFinishWhenReady(t *testing.T) {
	gs := gameengine.NewGameStateSeeded(2, 154101, nil)
	gs.Seats[0].CommanderNames = []string{"The Wise Mothman"}
	gs.Seats[1].Library = []*gameengine.Card{{Name: "Island"}}
	ascension := &gameengine.Permanent{Card: &gameengine.Card{Name: "Bloodchief Ascension"},
		Counters: map[string]int{"quest": 2}}
	gs.Seats[0].Battlefield = []*gameengine.Permanent{ascension}
	crank := &gameengine.Card{Name: "Mindcrank"}
	mill := &gameengine.Card{Name: "Fractured Sanity"}
	if got := mothmanComboCast(gs, 0, []*gameengine.Card{mill, crank}); got != nil {
		t.Fatal("uncharged Ascension should not override the general cast decision")
	}
	ascension.Counters["quest"] = 3
	if got := mothmanComboCast(gs, 0, []*gameengine.Card{mill, crank}); got != crank {
		t.Fatal("pilot did not choose the missing combo piece")
	}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, &gameengine.Permanent{Card: crank})
	if got := mothmanComboCast(gs, 0, []*gameengine.Card{{Name: "Sol Ring"}, mill}); got != mill {
		t.Fatal("pilot did not choose to start the ready combo")
	}
}
