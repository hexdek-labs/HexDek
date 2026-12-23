package gameengine

import "testing"

func TestPrintedSpellCost_RiverchurnMonumentRequiresTwoMana(t *testing.T) {
	gs := NewGameStateSeeded(4, 265102, nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	seat := gs.Seats[0]
	card := &Card{Name: "Riverchurn Monument", CMC: 2, ManaCostString: "{1}{U}", Types: []string{"artifact", "cost:1"}}
	seat.Hand = []*Card{card}
	AddMana(gs, seat, "U", 1, "Island")
	if err := CastSpell(gs, 0, card, nil); err == nil || len(seat.Hand) != 1 || seat.ManaPool != 1 {
		t.Fatalf("casting with one mana should fail without using the card or mana: %v", err)
	}
	AddMana(gs, seat, "C", 1, "Scavenger Grounds")
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatalf("casting with {1}{U} should succeed: %v", err)
	}
}
