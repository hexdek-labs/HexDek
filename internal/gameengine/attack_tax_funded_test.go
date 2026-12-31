package gameengine

import (
	"math/rand"
	"testing"
)

// Propaganda's attack tax was paid only from floating mana, so an attacker
// with untapped lands could never attack into it. The tax is a cost to
// attack (CR 508.1h, 508.1i): the attacking player taps sources for it.

func attackTaxGame(t *testing.T, taxer string) (*GameState, *Permanent, []*Permanent) {
	t.Helper()
	gs := NewGameState(4, rand.New(rand.NewSource(508)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "combat", "declare_attackers"
	gs.Seats[2].Lost, gs.Seats[3].Lost = true, true // seat 1 is the only defender
	addBattlefield(gs, 1, taxer, 0, 0, "enchantment")
	wurm := addBattlefield(gs, 0, "Craw Wurm", 6, 4, "creature")
	var lands []*Permanent
	for i := 0; i < 2; i++ {
		l := addBattlefield(gs, 0, "Wastes", 0, 0, "basic", "land")
		l.Card.TypeLine = "Basic Land"
		lands = append(lands, l)
	}
	return gs, wurm, lands
}

func TestAttackTax_PropagandaPaidWithLands(t *testing.T) {
	gs, wurm, lands := attackTaxGame(t, "Propaganda")
	DeclareAttackers(gs, 0)
	if !wurm.IsAttacking() {
		t.Fatalf("Craw Wurm should attack, paying Propaganda's {2} with the two Wastes")
	}
	for _, l := range lands {
		if !l.Tapped {
			t.Fatalf("both Wastes should be tapped for the tax")
		}
	}
}

// Sibling (not on the benchmark): Ghostly Prison; with one land the tax
// can't be paid and the creature doesn't attack.
func TestAttackTax_GhostlyPrisonUnaffordable(t *testing.T) {
	gs, wurm, lands := attackTaxGame(t, "Ghostly Prison")
	gs.Seats[0].Battlefield = removePerm(gs.Seats[0].Battlefield, lands[1])
	DeclareAttackers(gs, 0)
	if wurm.IsAttacking() || lands[0].Tapped {
		t.Fatalf("with one land the {2} can't be paid: no attack and no land tapped (attacking=%v tapped=%v)", wurm.IsAttacking(), lands[0].Tapped)
	}
	gs2, wurm2, _ := attackTaxGame(t, "Ghostly Prison")
	DeclareAttackers(gs2, 0)
	if !wurm2.IsAttacking() {
		t.Fatalf("with two lands Ghostly Prison's tax is paid and Craw Wurm attacks")
	}
}

func removePerm(list []*Permanent, p *Permanent) []*Permanent {
	out := list[:0]
	for _, q := range list {
		if q != p {
			out = append(out, q)
		}
	}
	return out
}
