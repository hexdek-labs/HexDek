package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape g11 #525-#532: Eternal Witness entered, its per_card handler
// returned Singularity Rupture, then the parsed AST trigger resolved and
// returned Forest too. One Witness returns one card.
func TestETBOwnershipSweep_EternalWitnessReturnsOneCard(t *testing.T) {
	gs := newGame(t, 2)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	seat := gs.Seats[0]
	seat.Library = []*gameengine.Card{{Name: "Island", Owner: 0, Types: []string{"land"}}}
	seat.Graveyard = []*gameengine.Card{
		{Name: "Forest", Owner: 0, Types: []string{"land"}},
		{Name: "Singularity Rupture", Owner: 0, Types: []string{"sorcery"}},
	}
	witness := &gameengine.Card{
		Name: "Eternal Witness", Owner: 0, Types: []string{"creature"}, BasePower: 2, BaseToughness: 1,
		AST: &gameast.CardAST{Name: "Eternal Witness", Abilities: []gameast.Ability{
			&gameast.Triggered{
				Trigger: gameast.Trigger{Event: "etb"},
				Effect: &gameast.Optional_{Body: &gameast.Recurse{
					Query:    gameast.Filter{Base: "card", Quantifier: "one", Targeted: true},
					FromZone: "your_graveyard", Destination: "hand",
				}},
			},
		}},
	}
	seat.Hand = []*gameengine.Card{witness}
	gameengine.MoveCard(gs, witness, 0, "hand", "battlefield", "test")
	gameengine.DrainStack(gs)

	if len(seat.Hand) != 1 || len(seat.Graveyard) != 1 {
		t.Fatalf("Eternal Witness returned %d cards (hand=%d, graveyard=%d), want 1", 2-len(seat.Graveyard), len(seat.Hand), len(seat.Graveyard))
	}
}

// Every swept name must have an OnETB handler; a typo would silently
// declare ownership for nothing.
func TestETBOwnershipSweep_EveryNameHasAnOnETBHandler(t *testing.T) {
	for _, name := range etbOwnershipSweep {
		if !HasETB(name) {
			t.Errorf("%q is in etbOwnershipSweep but has no OnETB handler", name)
		}
	}
}
