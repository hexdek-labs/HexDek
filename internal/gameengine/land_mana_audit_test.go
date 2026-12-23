package gameengine

import "testing"

func TestLandManaAudit_GroundsAndBogCannotCastSylvanLibrary(t *testing.T) {
	gs := NewGameStateSeeded(4, 265102, nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	seat := gs.Seats[0]
	grounds := &Permanent{Card: &Card{Name: "Scavenger Grounds", Types: []string{"land"}}}
	bog := &Permanent{Card: &Card{Name: "Bojuka Bog", Types: []string{"land"}, OracleTextCache: "{t}: add {b}."}}
	library := &Card{Name: "Sylvan Library", Types: []string{"enchantment"}, CMC: 2, ManaCostString: "{1}{G}"}
	seat.Battlefield = []*Permanent{grounds, bog}
	seat.Hand = []*Card{library}
	if !TapLandForMana(gs, seat, grounds, nil) || !TapLandForMana(gs, seat, bog, nil) {
		t.Fatal("both untapped lands should produce mana")
	}
	if seat.Mana.C != 1 || seat.Mana.B != 1 || seat.Mana.Any != 0 {
		t.Fatalf("ground and bog produced the wrong mana: %+v", seat.Mana)
	}
	if err := CastSpell(gs, 0, library, nil); err == nil || len(seat.Hand) != 1 || seat.ManaPool != 2 {
		t.Fatalf("a missing green pip should leave the mana and spell untouched: %v", err)
	}
	tomb := &Permanent{Card: &Card{Name: "Overgrown Tomb", Types: []string{"land", "swamp", "forest"}}}
	seat.Battlefield = append(seat.Battlefield, tomb)
	if !TapLandForMana(gs, seat, tomb, nil) || seat.Mana.G != 1 {
		t.Fatal("Overgrown Tomb should supply green for Library")
	}
	if err := CastSpell(gs, 0, library, nil); err != nil {
		t.Fatalf("Library should now be payable: %v", err)
	}
}
