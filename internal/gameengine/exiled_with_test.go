package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// "Cards exiled with <this object>" (exiled_with.go, CR §607.2a), end to
// end with verbatim prod rows (borrowRows): Patchwork Crawler activates
// its own "{2}{U}: Exile target creature card from your graveyard and put
// a +1/+1 counter on this creature", and then has the exiled Prodigal
// Sorcerer's "{T}: deal 1 damage". 4 seats, the Crawler on seat 1.
func TestExiledWith_PatchworkCrawlerBorrowsWhatItExiled(t *testing.T) {
	c := borrowCorpus(t)
	gs := NewGameState(4, rand.New(rand.NewSource(3)), nil)
	gs.Active, gs.Phase, gs.Step = 1, "main", "precombat_main"
	crawler := borrowPerm(gs, borrowCard(t, c, "Patchwork Crawler", 1, "creature"), 1)
	sorcerer := borrowCard(t, c, "Prodigal Sorcerer", 1, "creature")
	gs.Seats[1].Graveyard = append(gs.Seats[1].Graveyard, sorcerer)
	// An exile by a spell (no permanent source) is not "exiled with" it.
	other := borrowCard(t, c, "Prodigal Sorcerer", 2, "creature")
	gs.Seats[2].Exile = append(gs.Seats[2].Exile, other)

	idx := -1
	for i, ab := range crawler.Card.AST.Abilities {
		if a, ok := ab.(*gameast.Activated); ok && strings.Contains(a.Raw, "exile target creature card") {
			idx = i
		}
	}
	if idx < 0 {
		t.Fatalf("no exile ability on the Crawler row")
	}
	gs.Seats[1].ManaPool = 3
	if err := ActivateAbility(gs, 1, crawler, idx, nil); err != nil {
		t.Fatalf("activate: %v", err)
	}
	DrainStack(gs)
	if !cardIn(gs.Seats[1].Exile, sorcerer) {
		t.Fatalf("the Sorcerer was not exiled")
	}
	got := CardsExiledWith(gs, crawler)
	if len(got) != 1 || got[0] != sorcerer {
		t.Fatalf("cards exiled with the Crawler: %d, want the Sorcerer alone", len(got))
	}
	RefreshBorrowedActivated(gs, 1)
	if raws := borrowedRaws(crawler); strings.Join(raws, "|") != "{t}: this creature deals 1 damage to any target" {
		t.Errorf("Crawler borrowed %q, want the Sorcerer's ping", raws)
	}
	// The card leaves exile: no longer exiled with the Crawler.
	gs.Seats[1].Exile = nil
	if len(CardsExiledWith(gs, crawler)) != 0 {
		t.Errorf("a card that left exile is still exiled with the Crawler")
	}
}
