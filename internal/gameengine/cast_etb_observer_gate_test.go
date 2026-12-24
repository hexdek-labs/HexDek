package gameengine

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape g58 #503-#508: Temur Ascendancy ("Whenever a creature you control
// with power 4 or greater enters, you may draw a card") drew a card when
// it was cast and entered itself. Its trigger is the observer event
// ally_etb, which the cast-path ETB loop treated as a self-ETB.
func TestCastPathETB_ObserverTriggerDoesNotSeeItsOwnEntry(t *testing.T) {
	gs := NewGameState(2, rand.New(rand.NewSource(1)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	seat := gs.Seats[0]
	seat.Library = []*Card{{Name: "Negate", Owner: 0, Types: []string{"instant"}}}
	asc := &Card{
		Name: "Temur Ascendancy", Owner: 0, Types: []string{"enchantment"}, CMC: 3, ManaCostString: "{G}{U}{R}",
		AST: &gameast.CardAST{Name: "Temur Ascendancy", Abilities: []gameast.Ability{
			&gameast.Triggered{
				Trigger: gameast.Trigger{Event: "ally_etb"},
				Effect: &gameast.Optional_{Body: &gameast.Draw{
					Count: *gameast.NumInt(1), Target: gameast.Filter{Base: "self", Quantifier: "one"},
				}},
				Raw: "whenever a creature you control with power 4 or greater enters, you may draw a card",
			},
		}},
	}
	seat.Hand = []*Card{asc}
	AddMana(gs, seat, "G", 1, "Forest")
	AddMana(gs, seat, "U", 1, "Island")
	AddMana(gs, seat, "R", 1, "Mountain")

	if err := CastSpell(gs, 0, asc, nil); err != nil {
		t.Fatalf("cast failed: %v", err)
	}
	DrainStack(gs)
	if len(seat.Hand) != 0 || len(seat.Library) != 1 {
		t.Fatalf("Temur Ascendancy drew off its own entry: hand=%d library=%d", len(seat.Hand), len(seat.Library))
	}
}
