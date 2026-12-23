package per_card

import "testing"

func TestPhenaxGroupedMill_ReplacementAndTap(t *testing.T) {
	gs := newGame(t, 2)
	phenax := addPerm(gs, 0, "Phenax, God of Deception", "enchantment")
	creature := addPerm(gs, 0, "Creature", "creature")
	creature.Card.BasePower, creature.Card.BaseToughness = 1, 2
	addPerm(gs, 0, "Bruvac the Grandiloquent", "enchantment")
	addLibrary(gs, 1, "A", "B", "C", "D", "E")

	phenaxGrantedMill(gs, phenax, 0, nil)

	if milled := gs.Seats[1].Turn.Milled; milled != 4 || !creature.Tapped {
		t.Fatalf("milled %d, creature tapped=%t; want 4 and true", milled, creature.Tapped)
	}
}
