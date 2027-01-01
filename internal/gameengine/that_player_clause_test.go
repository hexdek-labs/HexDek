package gameengine

import (
	"math/rand"
	"testing"
)

// "that player <does ...>" in a trigger that recorded its event's player
// (a combat-damage trigger): that player does the rest of the sentence.
// 4 seats; seat 1 was dealt the damage.
func thatPlayerGame() (*GameState, *Permanent) {
	gs := NewGameState(4, rand.New(rand.NewSource(808)), nil)
	for s := 0; s < 4; s++ {
		gs.Seats[s].Life = 40
		for i := 0; i < 5; i++ {
			gs.Seats[s].Library = append(gs.Seats[s].Library, &Card{Name: "Library Card", Owner: s, Types: []string{"land"}})
		}
	}
	src := addBattlefield(gs, 0, "Specter", 2, 2, "creature")
	gs.resolvingItems = append(gs.resolvingItems, &StackItem{Controller: 0, Source: src, Card: src.Card, Kind: "triggered",
		HasEventCtx: true, EventSeat: 1, EventAmount: 2})
	return gs, src
}

// Blizzard Specter: "that player returns a permanent they control to its
// owner's hand".
func TestThatPlayer_BlizzardSpecterBounce(t *testing.T) {
	gs, src := thatPlayerGame()
	bear := addBattlefield(gs, 1, "Grizzly Bears", 2, 2, "creature")
	if !resolveResidualByText(gs, src, "that player returns a permanent they control to its owner's hand") {
		t.Fatal("the sentence is read")
	}
	if permanentOnBattlefield(gs, bear) || len(gs.Seats[1].Hand) != 1 {
		t.Fatal("seat 1 returns its Bears to hand")
	}
	if len(gs.Seats[0].Battlefield) != 1 {
		t.Fatal("the Specter's controller returns nothing")
	}
}

// Sibling, Crosstown Courier: "that player mills that many cards".
func TestThatPlayer_CrosstownCourierMill(t *testing.T) {
	gs, src := thatPlayerGame()
	if !resolveResidualByText(gs, src, "that player mills that many cards") {
		t.Fatal("the sentence is read")
	}
	if len(gs.Seats[1].Graveyard) != 2 || len(gs.Seats[0].Graveyard) != 0 {
		t.Fatalf("seat 1 mills 2: graveyards seat0=%d seat1=%d", len(gs.Seats[0].Graveyard), len(gs.Seats[1].Graveyard))
	}
}
