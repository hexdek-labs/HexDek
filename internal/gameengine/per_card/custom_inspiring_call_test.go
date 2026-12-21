package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
	"testing"
)

func TestUpstreamInspiringCallDrawProtectionAndExpiry(t *testing.T) {
	gs := newGame(t, 3)
	a := addPerm(gs, 0, "Counter creature", "creature")
	a.Card.BasePower = 2
	a.Card.BaseToughness = 2
	a.Counters["+1/+1"] = 1
	b := addPerm(gs, 0, "Unmarked creature", "creature")
	b.Card.BasePower = 2
	b.Card.BaseToughness = 2
	c := addPerm(gs, 1, "Opponent creature", "creature")
	c.Card.BasePower = 2
	c.Card.BaseToughness = 2
	c.Counters["+1/+1"] = 1
	d := addPerm(gs, 0, "Counter artifact", "artifact")
	d.Counters["+1/+1"] = 1
	addLibrary(gs, 0, "Draw 1", "Draw 2", "Draw 3")
	card := addCard(gs, 0, "Inspiring Call", "instant")
	item := &gameengine.StackItem{Card: card, Controller: 0}
	gameengine.PushStackItem(gs, item)
	gameengine.ResolveStackTop(gs)
	if len(gs.Seats[0].Hand) != 1 {
		t.Fatalf("draw only for friendly counter creatures, got %d", len(gs.Seats[0].Hand))
	}
	if !gs.HasKeywordOf(a, "indestructible") || gs.HasKeywordOf(b, "indestructible") || gs.HasKeywordOf(c, "indestructible") || gs.HasKeywordOf(d, "indestructible") {
		t.Fatal("wrong protection targets")
	}
	if gameengine.DestroyPermanent(gs, a, nil) {
		t.Fatal("destroyed protected creature")
	}
	// cleanup must expire the protection.
	gameengine.ScanExpiredDurations(gs, "ending", "cleanup")
	if gs.HasKeywordOf(a, "indestructible") {
		t.Fatal("keyword should expire")
	}
}
