package hat

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestMothmanPilotAudit_PrefersCounterDrawPayoff(t *testing.T) {
	gs := gameengine.NewGameStateSeeded(2, 154101, nil)
	gs.Seats[0].CommanderNames = []string{"The Wise Mothman"}
	gs.Seats[0].Library = []*gameengine.Card{{Name: "Island"}}
	perm := func(name string) *gameengine.Permanent {
		return &gameengine.Permanent{Card: &gameengine.Card{Name: name, Types: []string{"creature"}},
			Flags: map[string]int{}}
	}
	mothman, mage, danny, ally := perm("The Wise Mothman"), perm("Fathom Mage"), perm("Danny Pink"), perm("Ally")
	gs.Seats[0].Battlefield = []*gameengine.Permanent{mothman, mage, danny, ally}
	targets := []gameengine.Target{
		{Kind: gameengine.TargetKindPermanent, Permanent: danny},
		{Kind: gameengine.TargetKindPermanent, Permanent: ally},
		{Kind: gameengine.TargetKindPermanent, Permanent: mage},
	}
	hat := &YggdrasilHat{}
	if chosen := hat.ChooseCounterPayoffTarget(gs, 0, mothman, targets); chosen.Permanent != mage {
		t.Fatal("pilot did not choose Fathom Mage over ordinary targets")
	}
	danny.Flags["last_counter_placement_turn"] = gs.Turn + 1
	if chosen := hat.ChooseCounterPayoffTarget(gs, 0, mothman, targets[:2]); chosen.Permanent != ally {
		t.Fatal("pilot did not choose the creature that can still draw with Danny Pink")
	}
}
