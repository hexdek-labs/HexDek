package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Amalia's power-20 wipe filtered each Battlefield slice in place while
// MoveCard removed the dying creature from that same slice: the
// permanent after each victim was skipped and the one after it written
// twice (the live CardIdentity "appears in both seat N battlefield and
// seat N battlefield", real-deck harness seeds 1411 / 2879). It must
// destroy the other creatures and leave every other permanent listed
// exactly once.
func TestAmalia_Power20WipeKeepsEachPermanentOnce(t *testing.T) {
	gs := newGame(t, 2)
	amalia := addPerm(gs, 0, "Amalia Benavides Aguirre", "creature")
	amalia.Card.BasePower, amalia.Card.BaseToughness = 19, 19
	addLibrary(gs, 0, "Grizzly Bears") // nonland top card: explore adds a counter → 20

	bear := addPerm(gs, 1, "Grizzly Bears", "creature")
	bear.Card.BaseToughness = 2
	plains := addPerm(gs, 1, "Plains", "land")
	island := addPerm(gs, 1, "Island", "land")

	// Real games mint InstanceIDs; the id-keyed stale-reference purge is
	// what removed the dying creature from the slice under the filter.
	for _, p := range []*gameengine.Permanent{amalia, bear, plains, island} {
		gameengine.MintOGInstanceID(gs, p.Card)
	}

	amaliaExploreOnLifeGain(gs, amalia, map[string]interface{}{"seat": 0})

	if amalia.Power() != 20 {
		t.Fatalf("setup: Amalia power %d, want 20", amalia.Power())
	}
	count := map[*gameengine.Permanent]int{}
	for _, s := range gs.Seats {
		for _, p := range s.Battlefield {
			count[p]++
		}
	}
	if count[bear] != 0 {
		t.Errorf("the other creature survived the wipe")
	}
	if count[plains] != 1 || count[island] != 1 {
		t.Errorf("lands listed Plains=%d Island=%d, want 1 each", count[plains], count[island])
	}
	if count[amalia] != 1 {
		t.Errorf("Amalia listed %d times, want 1", count[amalia])
	}
}
