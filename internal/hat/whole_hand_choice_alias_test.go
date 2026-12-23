package hat

import (
	"fmt"
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Whole-hand answers must not hand back the caller's slice: callers
// (RunLondonMulligan, discard resolvers) remove the chosen cards from that
// same hand while iterating the result. The aliased London-bottom answer
// duplicated cards into libraries on prod (2026-12-23).
func TestYggdrasil_WholeHandChoicesDoNotAliasHand(t *testing.T) {
	gs := gameengine.NewGameStateSeeded(4, 1, nil)
	hand := make([]*gameengine.Card, 7)
	for i := range hand {
		hand[i] = &gameengine.Card{Name: fmt.Sprintf("Card %d", i), Types: []string{"creature"}, CMC: i + 1}
	}
	gs.Seats[0].Hand = hand
	h := NewYggdrasilHat(nil, 50)
	for name, got := range map[string][]*gameengine.Card{
		"ChooseBottomCards": h.ChooseBottomCards(gs, 0, hand, len(hand)),
		"ChooseDiscard":     h.ChooseDiscard(gs, 0, hand, len(hand)),
	} {
		if len(got) != len(hand) {
			t.Fatalf("%s returned %d cards, want %d", name, len(got), len(hand))
		}
		if &got[0] == &hand[0] {
			t.Fatalf("%s returned the caller's hand slice", name)
		}
	}
}
