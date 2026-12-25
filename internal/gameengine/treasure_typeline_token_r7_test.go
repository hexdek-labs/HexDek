package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r7 g605: Deadly Dispute's "create a Treasure token" exports as
// CreateToken{types: [treasure, artifact, token]}; it minted a blank
// "treasure artifact token Token" instead of a Treasure, so Gimbal counted
// it as a second artifact-token name.
func TestCreateToken_TreasureWithSpelledOutTypeLine(t *testing.T) {
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active, gs.Phase = 3, 0, "main"
	src := addBattlefield(gs, 0, "Deadly Dispute", 0, 0, "sorcery")
	resolveCreateToken(gs, src, &gameast.CreateToken{Count: *gameast.NumInt(1), Types: []string{"treasure", "artifact", "token"}})
	resolveCreateToken(gs, src, &gameast.CreateToken{Count: *gameast.NumInt(1), Types: []string{"treasure"}})
	var names []string
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() {
			names = append(names, p.Card.DisplayName())
			if !cardHasType(p.Card, "treasure") || !cardHasType(p.Card, "artifact") {
				t.Errorf("token %q types %v, want an artifact Treasure", p.Card.DisplayName(), p.Card.Types)
			}
		}
	}
	if len(names) != 2 || names[0] != names[1] {
		t.Fatalf("tokens %v: both creations should make the same Treasure token", names)
	}
}
