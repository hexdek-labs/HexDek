package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Animate Dead: "Enchanted creature gets -1/-0." The handler edited
// Card.BasePower, so the -1 stuck to the card forever: after the creature
// died its graveyard card was a 1/2, and every later reanimation lost
// another point. The -1/-0 must be a continuous effect tied to the Aura.
func TestAnimateDead_MinusOnePower_DoesNotStickToCard(t *testing.T) {
	gs, ghoul := reanimateFixture(t) // 4 seats; 2/2 Ghoul in seat 1's graveyard
	aura := &gameengine.Permanent{
		Card:       &gameengine.Card{Name: "Animate Dead", Owner: 3, Types: []string{"enchantment", "aura"}},
		Controller: 3, Owner: 3, Timestamp: gs.NextTimestamp(),
		Flags: map[string]int{}, Counters: map[string]int{},
	}
	gs.Seats[3].Battlefield = append(gs.Seats[3].Battlefield, aura)
	animateDeadETB(gs, aura)

	_, p := onlyPermanentFor(gs, ghoul)
	if p == nil {
		t.Fatal("Animate Dead did not return the Ghoul")
	}
	if aura.AttachedTo != p {
		t.Errorf("Animate Dead is not attached to the creature it returned")
	}
	if ch := gameengine.GetEffectiveCharacteristics(gs, p); ch.Power != 1 || ch.Toughness != 2 {
		t.Errorf("enchanted Ghoul is %d/%d, want 1/2", ch.Power, ch.Toughness)
	}
	if ghoul.BasePower != 2 {
		t.Errorf("Animate Dead rewrote the card's printed power: BasePower=%d, want 2", ghoul.BasePower)
	}

	gameengine.DestroyPermanent(gs, p, nil)
	if ghoul.BasePower != 2 {
		t.Errorf("Ghoul left the battlefield with BasePower=%d, want its printed 2", ghoul.BasePower)
	}
}
