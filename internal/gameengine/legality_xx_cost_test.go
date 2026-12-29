package gameengine

import "testing"

// A {X}{X} spell pays X for every {X} (CR 107.3i, #1966). The cost-paid
// check counted X once, so a {X}{X} cast with X=2 read "announced 3,
// spent 5, over-paid" (judge seed 7, 601.2f-h). Real CastSpell with the
// validator on.
func TestLegality_XXCost_NotFlaggedAsOverpay(t *testing.T) {
	gs := legalityFixture(t)
	card := &Card{Name: "Twin-X Sorcery", Owner: 0, Types: []string{"sorcery"}, ManaCostString: "{X}{X}{1}", CMC: 1}
	gs.Seats[0].Hand = []*Card{card}
	AddMana(gs, gs.Seats[0], "C", 5, "probe")
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatalf("CastSpell: %v", err)
	}
	if got := EnsureTypedPool(gs.Seats[0]).Total(); got != 0 {
		t.Fatalf("pool %d after {X}{X}{1} with 5 mana, want 0 (X=2) — fixture broken", got)
	}
	if got := violationsByRule(gs.Legality, "601.2f-h"); len(got) != 0 {
		t.Errorf("legitimate {X}{X} payment flagged: %v", got)
	}
}
