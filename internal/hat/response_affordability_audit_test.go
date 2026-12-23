package hat

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestResponseAffordabilityAudit_NonManaArtifactsDoNotFundCounters(t *testing.T) {
	for _, tc := range []struct {
		name string
		cost string
	}{
		{"Counterspell", "{U}{U}"},
		{"Arcane Denial", "{1}{U}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gs := gameengine.NewGameStateSeeded(4, 154101, nil)
			seat := gs.Seats[1]
			pilot := NewYggdrasilHatWithNoise(nil, 0, 0)
			pilot.comboPieceSet = map[string]bool{"Breach the Multiverse": true}
			seat.Hat = pilot
			counter := &gameengine.Card{
				Name: tc.name, Owner: 1, Types: []string{"instant"}, CMC: 2, ManaCostString: tc.cost,
				AST: &gameast.CardAST{Abilities: []gameast.Ability{
					&gameast.Activated{Effect: &gameast.CounterSpell{Target: gameast.Filter{Base: "spell"}}},
				}},
			}
			seat.Hand = []*gameengine.Card{counter}
			for _, name := range []string{"Mesmeric Orb", "Mindcrank", "Altar of the Brood"} {
				seat.Battlefield = append(seat.Battlefield, &gameengine.Permanent{
					Card: &gameengine.Card{Name: name, Types: []string{"artifact"}}, Controller: 1,
				})
			}
			incoming := gameengine.PushStackItem(gs, &gameengine.StackItem{
				Card:       &gameengine.Card{Name: "Breach the Multiverse", Types: []string{"sorcery"}, CMC: 7},
				Controller: 0,
			})
			if response := seat.Hat.ChooseResponse(gs, 1, incoming); response != nil {
				t.Fatal("the pilot offered a counterspell without any payable mana")
			}

			for range 2 {
				seat.Battlefield = append(seat.Battlefield, &gameengine.Permanent{
					Card: &gameengine.Card{Name: "Island", Types: []string{"land"}, TypeLine: "Basic Land — Island"},
					Controller: 1,
				})
			}
			gameengine.PriorityRound(gs)
			if len(gs.Stack) != 2 || gs.Stack[1].Card != counter {
				t.Fatal("the pilot did not cast the same counterspell with two Islands available")
			}
			gameengine.ResolveStackTop(gs)
			if !incoming.Countered {
				t.Fatal("the funded counterspell did not counter its target")
			}
		})
	}
}
