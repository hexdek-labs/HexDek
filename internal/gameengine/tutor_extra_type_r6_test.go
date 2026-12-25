package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r6 g503/g505: Growing Rites of Itlimoc's "reveal a creature card"
// exports Tutor{query: {base: card, extra: [creature]}} and took Xenagos,
// the Reveler, a planeswalker. A card type in Extra was ignored by the
// card-side filter.
func TestTutorFilter_CardTypeExtraIsRequired(t *testing.T) {
	q := gameast.Filter{Base: "card", Quantifier: "one", Targeted: true, Extra: []string{"creature"}}
	pw := &Card{Name: "Xenagos, the Reveler", Types: []string{"legendary", "planeswalker", "xenagos"}}
	bear := &Card{Name: "Grizzly Bears", Types: []string{"creature", "bear"}}
	if cardMatchesTutorFilter(pw, q) {
		t.Fatal("a planeswalker matched 'a creature card'")
	}
	if !cardMatchesTutorFilter(bear, q) {
		t.Fatal("a creature didn't match 'a creature card'")
	}

	gs := NewGameState(2, nil, nil)
	gs.Seats[0].Library = []*Card{pw, bear}
	ResolveTutorGeneric(gs, 0, &gameast.Tutor{Query: q, Destination: "hand", Count: *gameast.NumInt(1)})
	if len(gs.Seats[0].Hand) != 1 || gs.Seats[0].Hand[0] != bear {
		t.Fatalf("the tutor took %v, want Grizzly Bears", gs.Seats[0].Hand)
	}
}
