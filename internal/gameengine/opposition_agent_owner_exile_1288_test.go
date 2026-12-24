package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// #1288 — Opposition Agent exiles the card an opponent finds into its
// OWNER's exile pile, and the Agent's controller can still cast it from
// there (paying its cost) and gets it under their control.
func TestOppositionAgent_FoundCardInOwnersExileStillPlayable(t *testing.T) {
	gs := NewGameState(2, nil, nil)
	gs.Turn, gs.Active = 3, 1
	gs.Phase, gs.Step = "precombat_main", ""
	gs.Flags["opposition_agent_seat_1"] = 1

	golem := &Card{Name: "Big Golem", Owner: 0, Types: []string{"artifact", "creature"},
		CMC: 4, BasePower: 4, BaseToughness: 4}
	gs.Seats[0].Library = []*Card{golem, {Name: "Filler", Owner: 0}}

	ResolveTutorGeneric(gs, 0, &gameast.Tutor{
		Query:       gameast.Filter{Base: "creature"},
		Destination: "hand",
		Count:       *gameast.NumInt(1),
	})

	inOwnerExile := false
	for _, c := range gs.Seats[0].Exile {
		if c == golem {
			inOwnerExile = true
		}
	}
	if !inOwnerExile {
		t.Fatalf("found card not in its owner's exile; owner exile=%d agent exile=%d",
			len(gs.Seats[0].Exile), len(gs.Seats[1].Exile))
	}
	for _, c := range gs.Seats[1].Exile {
		if c == golem {
			t.Fatalf("found card filed in the Agent controller's exile")
		}
	}

	g := GetZoneCastGrant(gs, golem)
	if g == nil {
		t.Fatal("no zone-cast grant on the found card")
	}
	// The owner cannot use the Agent controller's grant.
	gs.Seats[0].ManaPool = 4
	EnsureTypedPool(gs.Seats[0])
	gs.Seats[0].Mana.C = 4
	if _, err := CastFromZone(gs, 0, golem, ZoneExile, g, nil); err == nil {
		t.Fatalf("the searcher cast the card on the Agent controller's grant")
	}

	s := gs.Seats[1]
	s.ManaPool = 4
	EnsureTypedPool(s)
	s.Mana.C = 4
	if _, err := CastFromZone(gs, 1, golem, ZoneExile, g, nil); err != nil {
		t.Fatalf("Agent controller could not cast the found card from its owner's exile: %v", err)
	}
	DrainStack(gs)
	var got *Permanent
	for _, p := range gs.Seats[1].Battlefield {
		if p.Card == golem {
			got = p
		}
	}
	if got == nil || got.Controller != 1 || got.Card.Owner != 0 {
		t.Fatalf("found card should be on the Agent controller's battlefield, owned by seat 0; got %+v", got)
	}
	for _, c := range gs.Seats[0].Exile {
		if c == golem {
			t.Fatalf("card still in its owner's exile after being cast")
		}
	}
}
