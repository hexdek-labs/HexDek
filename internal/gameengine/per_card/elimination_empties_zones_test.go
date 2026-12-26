package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// CR 800.4a: when a player leaves the game, every object they own leaves
// the game. A departed seat's graveyard must stop counting toward "cards in
// all graveyards" (Lord of Extinction), and a surviving player's card that
// happened to sit in the leaver's exile must not vanish with them.
func TestElimination_EmptiesLeaverZones_LordOfExtinction(t *testing.T) {
	Reset()
	gs := newGame(t, 4)
	loe := addPerm(gs, 0, "Lord of Extinction", "creature", "legendary")
	mk := func(owner int, name string) *gameengine.Card {
		c := &gameengine.Card{Name: name, Owner: owner}
		gameengine.MintOGInstanceID(gs, c)
		return c
	}
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, mk(0, "A"))
	gs.Seats[1].Graveyard = append(gs.Seats[1].Graveyard, mk(1, "B"))
	gs.Seats[3].Graveyard = append(gs.Seats[3].Graveyard, mk(3, "C"))
	for i := 0; i < 5; i++ {
		gs.Seats[2].Graveyard = append(gs.Seats[2].Graveyard, mk(2, "Dead"))
	}
	gs.Seats[2].Hand = append(gs.Seats[2].Hand, mk(2, "DeadHand"))
	survivorCard := mk(3, "Survivor's Exiled Card")
	gs.Seats[2].Exile = append(gs.Seats[2].Exile, survivorCard)
	gameengine.InvokeETBHook(gs, loe)

	if ch := gameengine.GetEffectiveCharacteristics(gs, loe); ch.Power != 8 {
		t.Fatalf("fixture: expected 8 cards in all graveyards, got %d", ch.Power)
	}

	gs.Seats[2].Lost = true
	gameengine.HandleSeatElimination(gs, 2)
	gs.InvalidateCharacteristicsCache()

	if ch := gameengine.GetEffectiveCharacteristics(gs, loe); ch.Power != 3 || ch.Toughness != 3 {
		t.Errorf("Lord of Extinction still counts the departed seat's graveyard: got %d/%d, want 3/3", ch.Power, ch.Toughness)
	}
	s2 := gs.Seats[2]
	if len(s2.Graveyard)+len(s2.Hand)+len(s2.Exile)+len(s2.Library)+len(s2.CommandZone) != 0 {
		t.Errorf("departed seat still holds cards: gy=%d hand=%d exile=%d", len(s2.Graveyard), len(s2.Hand), len(s2.Exile))
	}
	found := false
	for _, c := range gs.Seats[3].Exile {
		if c == survivorCard {
			found = true
		}
	}
	if !found {
		t.Error("a surviving player's card in the leaver's exile vanished instead of staying in exile under its owner")
	}
}
