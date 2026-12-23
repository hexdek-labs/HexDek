package gameengine

import "testing"

func TestResponseFundingAudit_LaterRockEnablesEarlierSignet(t *testing.T) {
	for _, withStarter := range []bool{true, false} {
		name := "signet alone"
		if withStarter {
			name = "later rock funds signet"
		}
		t.Run(name, func(t *testing.T) {
			gs := NewGameStateSeeded(2, 154101, nil)
			counter := makeEmptyCostCounter("Arcane Denial", 2, 1)
			counter.ManaCostString = "{1}{U}"
			seat := gs.Seats[1]
			seat.Hand = []*Card{counter}
			signet := &Permanent{Card: &Card{Name: "Dimir Signet", Types: []string{"artifact"}}, Controller: 1}
			seat.Battlefield = []*Permanent{signet}
			if withStarter {
				starter := &Permanent{Card: &Card{Name: "Arcane Signet", Types: []string{"artifact"}}, Controller: 1}
				seat.Battlefield = append(seat.Battlefield, starter)
			}
			seat.Hat = &auditCounterResponseHat{card: counter}
			incoming := PushStackItem(gs, &StackItem{Card: &Card{Name: "Spell", Types: []string{"instant"}}})
			PriorityRound(gs)
			if !withStarter {
				if signet.Tapped || seat.ManaPool != 0 || len(seat.Hand) != 1 || len(gs.Stack) != 1 {
					t.Fatal("a Signet with no starting mana should leave the card and mana source untouched")
				}
				return
			}
			if len(gs.Stack) != 2 || !signet.Tapped {
				t.Fatal("the later rock should fund the Signet and put the counter on the stack")
			}
			ResolveStackTop(gs)
			if !incoming.Countered {
				t.Fatal("the funded response did not counter the incoming spell")
			}
		})
	}
}
