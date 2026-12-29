package gameengine

import (
	"math/rand"
	"strings"
	"testing"
)

// #1968 — the battlefield-entry chokepoint re-mints a token whose ID was
// minted for another owner, and leaves a real card alone.

func mintOwnerGame() *GameState {
	return NewGameState(4, rand.New(rand.NewSource(1)), nil)
}

// A token minted for seat 3 and then handed to seat 1 (the mintTokens
// shape) gets a seat-1 ID on entry; the old ID is retired and the
// lineage kept.
func TestTokenMintOwner1968_TokenRemintedForItsOwner(t *testing.T) {
	gs := mintOwnerGame()
	tok := &Card{Name: "Zombie Copy", Owner: 3, Types: []string{"token", "creature"}, Colors: []string{"B"}}
	MintTokenInstanceID(gs, tok, "h3OGB300007", "")
	old := tok.InstanceID
	tok.Owner = 1
	if !EnforceBattlefieldUniqueInstanceID(gs, tok, 1) {
		t.Fatal("no re-mint for a token minted for another owner")
	}
	if !strings.HasPrefix(tok.InstanceID, "h1TK") {
		t.Errorf("id %q, want h1TK...", tok.InstanceID)
	}
	if tok.SourceInstanceID != "h3OGB300007" {
		t.Errorf("lineage lost: SourceInstanceID %q", tok.SourceInstanceID)
	}
	if _, ceased := gs.CeasedInstanceIDs[old]; !ceased {
		t.Errorf("old id %s not retired", old)
	}
	gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, &Permanent{Card: tok, Owner: 1, Controller: 1})
	if err := checkOwnerImmutability(gs); err != nil {
		t.Error(err)
	}
}

// A real card whose owner was overwritten keeps its ID: that is an
// ownership corruption the invariant must still report.
func TestTokenMintOwner1968_RealCardNotReminted(t *testing.T) {
	gs := mintOwnerGame()
	c := &Card{Name: "Renata, Called to the Hunt", Owner: 1, Types: []string{"legendary", "creature"}, Colors: []string{"G"}, CMC: 4}
	MintOGInstanceID(gs, c)
	id := c.InstanceID
	c.Owner = 0
	EnforceBattlefieldUniqueInstanceID(gs, c, 0)
	if c.InstanceID != id {
		t.Fatalf("real card re-minted %s -> %s", id, c.InstanceID)
	}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, &Permanent{Card: c, Owner: 0, Controller: 0})
	if err := checkOwnerImmutability(gs); err == nil {
		t.Error("OwnerImmutability no longer reports an overwritten real-card owner")
	}
}
