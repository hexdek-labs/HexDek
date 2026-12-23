package tournament

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

func TestMothmanFriendlyCounters_AnnouncesOnlyOwnCreatures(t *testing.T) {
	gs := gameengine.NewGameStateSeeded(4, 265102, nil)
	gs.Active = 0
	player := gs.Seats[0]
	player.CommanderNames = []string{"The Wise Mothman"}
	player.Hat = hat.NewYggdrasilHatWithNoise(nil, 0, 0)
	gameengine.EnsureTypedPool(player).Add("U", 2)
	player.ManaPool = 2

	creature := func(name string, controller int, extraTypes ...string) *gameengine.Permanent {
		return &gameengine.Permanent{
			Card: &gameengine.Card{
				Name: name, Owner: controller, Types: append([]string{"creature"}, extraTypes...),
				BasePower: 2, BaseToughness: 3,
			},
			Controller: controller,
			Owner:      controller,
		}
	}
	mothman := creature("The Wise Mothman", 0)
	zellix := creature("Zellix, Sanity Flayer", 0, "horror")
	token := creature("Horror Token", 0, "token", "horror")
	treebeard := creature("Treebeard, Gracious Host", 1)
	treebeard.Flags = map[string]int{"ward_cost": 2}
	frodo := creature("Frodo, Adventurous Hobbit", 1)
	player.Battlefield = []*gameengine.Permanent{token, zellix, mothman}
	gs.Seats[1].Battlefield = []*gameengine.Permanent{treebeard, frodo}

	item := gameengine.PushCreatureCounterTrigger(gs, mothman, 5)
	if item == nil || len(item.Targets) != 3 {
		t.Fatalf("wanted three targets and two unused choices, got %+v", item)
	}
	for _, want := range []*gameengine.Permanent{mothman, zellix, token} {
		if want.Counters["+1/+1"] != 1 {
			t.Errorf("%s did not receive a counter", want.Card.DisplayName())
		}
	}
	if player.ManaPool != 2 || treebeard.Counters["+1/+1"] != 0 || frodo.Counters["+1/+1"] != 0 {
		t.Fatal("the player must keep their mana and leave opposing creatures alone")
	}

	// A trigger can still resolve once its source leaves the battlefield.
	player.Battlefield = nil
	item = gameengine.PushCreatureCounterTrigger(gs, mothman, 2)
	if item == nil || len(item.Targets) != 0 {
		t.Fatalf("wanted zero announced targets with no friendly creatures, got %+v", item)
	}
}
