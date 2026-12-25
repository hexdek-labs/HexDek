package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r6 g502 #887: Muster the Departed's morbid populate made a blank
// 0/0 "copy_token" instead of a copy of the 1/1 flying Spirit. The exporter
// renders "populate" as CreateToken{types: [copy_token]}.
func TestPopulate_CopyTokenNodeCopiesACreatureToken(t *testing.T) {
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	src := addBattlefield(gs, 0, "Muster the Departed", 0, 0, "enchantment")
	spirit := CreateCreatureToken(gs, 0, "Spirit", []string{"creature", "spirit"}, 1, 1)
	if spirit == nil {
		t.Fatal("no Spirit token")
	}
	spirit.Card.Colors = []string{"W"}
	before := len(gs.Seats[0].Battlefield)
	resolveCreateToken(gs, src, &gameast.CreateToken{Count: *gameast.NumInt(1), Types: []string{"copy_token"}})
	if got := len(gs.Seats[0].Battlefield); got != before+1 {
		t.Fatalf("battlefield %d -> %d, want one new token", before, got)
	}
	tok := gs.Seats[0].Battlefield[len(gs.Seats[0].Battlefield)-1]
	if !tok.IsToken() || !cardHasType(tok.Card, "spirit") || tok.Power() != 1 || tok.Toughness() != 1 {
		t.Fatalf("populated token %q types=%v %d/%d, want a 1/1 Spirit copy", tok.Card.Name, tok.Card.Types, tok.Power(), tok.Toughness())
	}
	for _, ty := range tok.Card.Types {
		if ty == "copy_token" {
			t.Fatal("populate minted a literal copy_token")
		}
	}
}
