package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// hostage_taker_cast_unlink_1334_test.go — #1334. Hostage Taker's
// controller may cast the card it exiled. Casting it moves the card out
// of exile, so it is a new object and Hostage Taker no longer tracks it.
// The cast-from-exile path left Hostage Taker's ExiledByMe / LinkedExile
// pointing at the card, so ExileLinkageIntegrity failed ("in ExiledByMe
// but the card is not present in any seat's exile") and Hostage Taker
// leaving later tried to "return" a card that was already elsewhere.

func TestHostageTaker_CastingTheExiledCardBreaksTheLink(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "precombat_main", ""
	victim := stampCreaturePT(addPerm(gs, 1, "Big Golem", "creature", "artifact"), 4, 4)
	victim.Card.CMC = 6
	ht := stampCreaturePT(addPerm(gs, 0, "Hostage Taker", "creature"), 2, 3)
	gameengine.InvokeETBHook(gs, ht)
	if len(ht.LinkedExile) != 1 {
		t.Fatalf("setup: Hostage Taker should hold 1 linked card, got %d", len(ht.LinkedExile))
	}
	if err := castStolen(t, gs, victim.Card, 6); err != nil {
		t.Fatalf("cast the stolen card: %v", err)
	}

	if len(ht.LinkedExile) != 0 || len(ht.ExiledByMe) != 0 {
		t.Fatalf("Hostage Taker still claims the card after it was cast out of exile: LinkedExile=%d ExiledByMe=%v",
			len(ht.LinkedExile), ht.ExiledByMe)
	}
	if victim.Card.ExiledByTimestamp != 0 {
		t.Fatalf("cast card still carries ExiledByTimestamp=%d", victim.Card.ExiledByTimestamp)
	}
	for _, v := range gameengine.RunAllInvariants(gs) {
		if strings.Contains(v.Name, "ExileLinkage") {
			t.Fatalf("invariant after cast: %s: %s", v.Name, v.Message)
		}
	}

	// Resolve it, then Hostage Taker leaves: the card stays with its new
	// controller (no linked return of a card that is not in exile).
	gameengine.DrainStack(gs)
	gameengine.DestroyPermanent(gs, ht, nil)
	onSeat0 := false
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == victim.Card {
			onSeat0 = true
		}
	}
	if !onSeat0 {
		t.Fatalf("the cast card left seat 0's battlefield when Hostage Taker died")
	}
}
