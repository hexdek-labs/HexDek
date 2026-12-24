package tournament

import (
	"fmt"
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// Regression for the 2026-12-23 prod CardIdentity flood ("card X appears
// in both seat N library and seat N library"). The free multiplayer
// mulligan (#1155) made a seat that never keeps draw a final seven and
// bottom all seven of them. YggdrasilHat.ChooseBottomCards answered a
// whole-hand request by returning seat.Hand itself, and RunLondonMulligan
// shifted that same array while iterating it, so cards were bottomed
// twice and others stayed in hand.

func checkOpeningZones(t *testing.T, seat *gameengine.Seat, total int) {
	t.Helper()
	seen := map[*gameengine.Card]string{}
	for _, z := range []struct {
		name  string
		cards []*gameengine.Card
	}{{"library", seat.Library}, {"hand", seat.Hand}} {
		for _, c := range z.cards {
			if prev, dup := seen[c]; dup {
				t.Fatalf("card %q is in both %s and %s", c.DisplayName(), prev, z.name)
			}
			seen[c] = z.name
		}
	}
	if len(seen) != total {
		t.Fatalf("library+hand hold %d distinct cards, want %d", len(seen), total)
	}
}

func spellOnlyLibrary(n int) []*gameengine.Card {
	lib := make([]*gameengine.Card, n)
	for i := range lib {
		lib[i] = &gameengine.Card{
			Name:  fmt.Sprintf("Spell %02d", i),
			Types: []string{"creature"},
			CMC:   i%6 + 1,
			Owner: 0,
		}
	}
	return lib
}

// alwaysMulliganYggdrasil is a YggdrasilHat that never keeps. Since #1197
// YggdrasilHat itself keeps any hand once keeping would leave four cards
// or fewer, so the seat-never-keeps shape that reaches the whole-hand
// bottom request is forced here; ChooseBottomCards is still Yggdrasil's.
type alwaysMulliganYggdrasil struct {
	*hat.YggdrasilHat
}

func (alwaysMulliganYggdrasil) ChooseMulligan(*gameengine.GameState, int, []*gameengine.Card) bool {
	return true
}

func TestLondonMulligan_YggdrasilBottomsWholeHandWithoutDuplicates(t *testing.T) {
	gs := gameengine.NewGameStateSeeded(4, 20261223, nil)
	seat := gs.Seats[0]
	seat.Library = spellOnlyLibrary(99)
	// The seat runs every mulligan and must bottom its whole final hand
	// through YggdrasilHat.ChooseBottomCards.
	seat.Hat = alwaysMulliganYggdrasil{hat.NewYggdrasilHat(nil, 50)}
	RunLondonMulligan(gs, 0)

	if got := gs.MulliganHistory[0].MulligansTaken; got != 8 {
		t.Fatalf("mulligans taken = %d, want 8 (7 counted + 1 free)", got)
	}
	if len(seat.Hand) != 0 {
		t.Fatalf("hand = %d cards after seven counted mulligans, want 0", len(seat.Hand))
	}
	checkOpeningZones(t, seat, 99)
}

// aliasingBottomHat returns the caller's hand slice, the shape that broke.
type aliasingBottomHat struct {
	gameengine.Hat
	remaining int
}

func (*aliasingBottomHat) ObserveEvent(*gameengine.GameState, int, *gameengine.Event) {}

func (h *aliasingBottomHat) ChooseMulligan(*gameengine.GameState, int, []*gameengine.Card) bool {
	if h.remaining == 0 {
		return false
	}
	h.remaining--
	return true
}

func (*aliasingBottomHat) ChooseBottomCards(_ *gameengine.GameState, _ int, hand []*gameengine.Card, count int) []*gameengine.Card {
	return hand[:count]
}

func TestLondonMulligan_AliasedBottomChoiceCannotDuplicate(t *testing.T) {
	for _, mulligans := range []int{3, 5, 8} {
		gs := gameengine.NewGameStateSeeded(4, 7, nil)
		seat := gs.Seats[0]
		seat.Library = spellOnlyLibrary(99)
		seat.Hat = &aliasingBottomHat{remaining: mulligans}
		RunLondonMulligan(gs, 0)
		if want := 7 - (mulligans - 1); len(seat.Hand) != want {
			t.Fatalf("%d mulligans: hand = %d, want %d", mulligans, len(seat.Hand), want)
		}
		checkOpeningZones(t, seat, 99)
	}
}
