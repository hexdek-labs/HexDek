package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1292 — Ragost, Deft Gastronaut's per_card handler implemented
// "whenever you sacrifice a Food, Ragost deals damage equal to that Food's
// mana value", which is not on the card. Sacrificing a Food must not make
// Ragost deal damage by itself.
func TestRagost_SacrificingAFoodDealsNoUnprintedDamage(t *testing.T) {
	gs := newGame(t, 2)
	addPerm(gs, 0, "Ragost, Deft Gastronaut", "legendary", "creature", "lizard", "employee")
	food := addPerm(gs, 0, "Gingerbread Cabin Food", "artifact", "food")
	food.Card.CMC = 3
	life := gs.Seats[1].Life
	gameengine.SacrificePermanent(gs, food, "test")
	gameengine.DrainStack(gs)
	if got := gs.Seats[1].Life; got != life {
		t.Errorf("opponent life %d -> %d after a Food sacrifice", life, got)
	}
	for _, e := range gs.EventLog {
		if e.Kind == "damage" && e.Source == "Ragost, Deft Gastronaut" {
			t.Errorf("Ragost dealt %d damage from a Food sacrifice", e.Amount)
		}
		if e.Kind == "per_card_handler" && e.Source == "Ragost, Deft Gastronaut" {
			t.Errorf("Ragost per_card handler fired: %v", e.Details)
		}
	}
}
