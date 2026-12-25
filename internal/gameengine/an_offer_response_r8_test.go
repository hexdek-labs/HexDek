package gameengine

import "testing"

// Tape r8 g705 #337-#347: S3 cast An Offer You Can't Refuse in response to
// S0's Deadly Dispute. It countered the spell, and S0 got no Treasures.
// The response path (PriorityRound) put only the counter sentence on the
// stack (counterSpellEffect), so "Its controller creates two Treasure
// tokens" never resolved. #1519's test cast it through CastSpell, which
// uses the whole spell body.
func TestAnOffer_ResponseCastGivesTheCounteredSpellsControllerTwoTreasures(t *testing.T) {
	gs := NewGameStateSeeded(2, 154101, nil)
	gs.Turn, gs.Active = 3, 0
	offer := offerCard(t)
	offer.Owner = 1
	gs.Seats[1].Hand = []*Card{offer}
	gs.Seats[1].Battlefield = []*Permanent{untappedLand("Island", 1)}
	gs.Seats[1].Hat = &auditCounterResponseHat{card: offer}
	incoming := PushStackItem(gs, &StackItem{Controller: 0, Card: &Card{Name: "Deadly Dispute", Owner: 0, Types: []string{"instant"}}, Kind: "spell"})
	PriorityRound(gs)
	if len(gs.Stack) != 2 {
		t.Fatalf("stack depth = %d, want An Offer above Deadly Dispute", len(gs.Stack))
	}
	DrainStack(gs)
	if !incoming.Countered {
		t.Fatal("An Offer didn't counter Deadly Dispute")
	}
	if got := treasuresOf(gs, 0); got != 2 {
		t.Fatalf("the countered spell's controller has %d Treasures, want 2", got)
	}
	if got := treasuresOf(gs, 1); got != 0 {
		t.Fatalf("An Offer's caster got %d Treasures, want 0", got)
	}
}
