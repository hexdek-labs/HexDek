package gameengine

import "testing"

func TestResponseAffordabilityAudit_RejectionDoesNotTapPartialMana(t *testing.T) {
	gs := NewGameStateSeeded(2, 154101, nil)
	seat := gs.Seats[1]
	counter := makeEmptyCostCounter("Counterspell", 2, 1)
	counter.ManaCostString = "{U}{U}"
	island := untappedLand("Island", 1)
	island.Card.TypeLine = "Basic Land — Island"
	seat.Battlefield = []*Permanent{island}
	seat.Hand = []*Card{counter}
	seat.Hat = &auditCounterResponseHat{card: counter}
	game := PushStackItem(gs, &StackItem{Card: &Card{Name: "Spell", Types: []string{"instant"}}})
	PriorityRound(gs)
	if island.Tapped || seat.ManaPool != 0 || len(seat.Hand) != 1 || seat.Hand[0] != counter ||
		len(gs.Stack) != 1 || gs.Stack[0] != game {
		t.Fatal("an unaffordable counter proposal changed the battlefield, hand, or stack")
	}
	for _, event := range gs.EventLog {
		if event.Kind == "response_rejected" && event.Source == "Counterspell" {
			attempted, ok := event.Details["attempted_sources"].([]string)
			if !ok || len(attempted) != 0 {
				t.Fatalf("rejected counter attempted to tap sources: %v", event.Details)
			}
			return
		}
	}
	t.Fatal("the counter proposal was rejected without recording evidence")
}

func TestResponseAffordabilityAudit_GenericDiscountKeepsBlueRequirement(t *testing.T) {
	card := makeEmptyCostCounter("Arcane Denial", 2, 1)
	card.ManaCostString = "{1}{U}"
	for _, tc := range []struct {
		slot int
		want bool
	}{
		{manaSlotU, true},
		{manaSlotC, false},
	} {
		var estimate ColoredManaEstimate
		estimate.Fixed[tc.slot] = 1
		if got := CanPayCounterResponse(estimate, card, 1, false); got != tc.want {
			t.Errorf("one mana in slot %d: payable = %t, want %t", tc.slot, got, tc.want)
		}
	}
}
