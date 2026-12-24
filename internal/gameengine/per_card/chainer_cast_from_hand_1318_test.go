package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// chainer_cast_from_hand_1318_test.go — #1318 remainder. Chainer, Nightmare
// Adept: "Whenever a nontoken creature you control enters, if you didn't
// cast it from your hand, it gains haste." The handler read
// ctx["from_zone"], which the permanent_etb event never set, so creatures
// cast from hand got haste too (tape g101 #469).

func chainerOnBoard(gs *gameengine.GameState) *gameengine.Permanent {
	return addPerm(gs, 0, "Chainer, Nightmare Adept", "creature", "legendary")
}

func findPerm(gs *gameengine.GameState, seat int, c *gameengine.Card) *gameengine.Permanent {
	for _, p := range gs.Seats[seat].Battlefield {
		if p.Card == c {
			return p
		}
	}
	return nil
}

func TestChainer_NoHasteForCreatureCastFromHand(t *testing.T) {
	gs := newGame(t, 2)
	gs.Active = 0
	chainerOnBoard(gs)
	bear := addCard(gs, 0, "Grizzly Bears", "creature")
	bear.BasePower, bear.BaseToughness = 2, 2
	gameengine.PushStackItem(gs, &gameengine.StackItem{Controller: 0, Card: bear})
	gameengine.ResolveStackTop(gs)
	p := findPerm(gs, 0, bear)
	if p == nil {
		t.Fatal("bear did not resolve onto the battlefield")
	}
	if p.HasKeyword("haste") || !p.SummoningSick {
		t.Fatalf("a creature cast from hand got Chainer's haste")
	}
}

func TestChainer_HasteForCreatureCastFromGraveyard(t *testing.T) {
	gs := newGame(t, 2)
	gs.Active = 0
	chainerOnBoard(gs)
	bear := addCard(gs, 0, "Grizzly Bears", "creature")
	bear.BasePower, bear.BaseToughness = 2, 2
	gameengine.PushStackItem(gs, &gameengine.StackItem{Controller: 0, Card: bear, CastZone: gameengine.ZoneGraveyard})
	gameengine.ResolveStackTop(gs)
	p := findPerm(gs, 0, bear)
	if p == nil {
		t.Fatal("bear did not resolve onto the battlefield")
	}
	if !p.HasKeyword("haste") && p.SummoningSick {
		t.Fatalf("a creature cast from the graveyard should gain haste")
	}
}
