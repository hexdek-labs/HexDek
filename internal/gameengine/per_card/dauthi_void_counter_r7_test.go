package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r7 g601 #1135-1148: Dauthi Voidwalker's sacrifice ability chose
// Norin the Wary, exiled by its own trigger (no void counter), and let its
// controller cast it for free. Only a card Dauthi's replacement exiled has
// a void counter.
func TestDauthiVoidwalkerR7_ChoosesOnlyVoidCounterCards(t *testing.T) {
	gs := newGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 9, 0, "main", "precombat_main"
	dauthi := addPerm(gs, 0, "Dauthi Voidwalker", "creature")
	dauthi.Card.BasePower, dauthi.Card.BaseToughness = 3, 2
	gameengine.FirePermanentETBTriggers(gs, dauthi)
	gameengine.DrainStack(gs)

	// Seat 2's creature dies: exiled with a void counter.
	bear := addPerm(gs, 2, "Grizzly Bears", "creature", "cmc:2")
	bear.Card.BasePower, bear.Card.BaseToughness = 2, 2
	gameengine.DestroyPermanent(gs, bear, nil)
	gameengine.DrainStack(gs)
	if !cardInZone(gs.Seats[2].Exile, bear.Card) || !gameengine.HasVoidCounter(bear.Card) {
		t.Fatal("Dauthi didn't exile the opponent's dying creature with a void counter")
	}
	// Seat 3's Norin exiled itself: no void counter, higher mana value.
	norin := addCard(gs, 3, "Norin the Wary", "creature", "cmc:5")
	gs.Seats[3].Exile = append(gs.Seats[3].Exile, norin)

	dauthiVoidwalkerActivate(gs, dauthi, 0, map[string]interface{}{})

	if _, ok := gs.ZoneCastGrants[norin]; ok {
		t.Fatal("Dauthi let its controller cast Norin, which has no void counter")
	}
	if _, ok := gs.ZoneCastGrants[bear.Card]; !ok {
		t.Fatal("Dauthi didn't offer the card with a void counter")
	}
}
