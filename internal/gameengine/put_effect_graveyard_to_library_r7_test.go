package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r7 g601: Bow of Nylea's fourth mode ("put up to four target cards
// from your graveyard on the bottom of your library in any order",
// exported as a put_effect residual) milled a card from library to
// graveyard instead.
func TestPutEffect_GraveyardToBottomOfLibrary(t *testing.T) {
	gs := newTestGame(t, 2)
	src := addBattlefield(gs, 0, "Bow of Nylea", 0, 0, "artifact", "enchantment")
	s := gs.Seats[0]
	for i := 0; i < 6; i++ {
		s.Graveyard = append(s.Graveyard, &Card{Name: "GY", Owner: 0, Types: []string{"creature"}})
	}
	s.Library = append(s.Library, &Card{Name: "Top", Owner: 0, Types: []string{"land"}})
	libBefore, gyBefore := len(s.Library), len(s.Graveyard)
	ResolveEffect(gs, src, &gameast.ModificationEffect{ModKind: "put_effect",
		Args: []interface{}{"put up to four target cards from your graveyard on the bottom of your library in any order"}})
	if d := len(s.Library) - libBefore; d != 4 {
		t.Fatalf("library changed by %d, want +4", d)
	}
	if d := gyBefore - len(s.Graveyard); d != 4 {
		t.Fatalf("graveyard changed by -%d, want -4", d)
	}
	if s.Library[0].Name != "Top" {
		t.Fatalf("top of library is %q; the cards go on the bottom", s.Library[0].Name)
	}
}
