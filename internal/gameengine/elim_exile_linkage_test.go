package gameengine

import (
	"strings"
	"testing"
)

// Regression from #1718 (prod ExileLinkageIntegrity: Hostage Taker /
// Oblivion Ring / Banisher Priest "has InstanceID ... in ExiledByMe but
// the card is not present in any seat's exile"). Seat 0's Oblivion Ring
// exiles a card owned by seat 2. When seat 2 leaves the game, that card
// leaves the game with it (CR 800.4a) — the O-Ring must stop claiming it.
// #1718 emptied the leaver's exile but left the O-Ring's linkage.
func elimLinkageFixture(t *testing.T) (*GameState, *Permanent, *Card) {
	t.Helper()
	gs := newTestGame(t, 4)
	oring := addBattlefield(gs, 0, "Oblivion Ring", 0, 0, "enchantment")
	victim := &Card{Name: "Victim", Owner: 2, Types: []string{"creature"}}
	MintOGInstanceID(gs, victim)
	gs.Seats[2].Hand = append(gs.Seats[2].Hand, victim)
	ExileLinked(gs, oring, victim, 2, "hand")
	if len(oring.ExiledByMe) != 1 {
		t.Fatalf("fixture: O-Ring should hold the exiled card's linkage, got %v", oring.ExiledByMe)
	}
	return gs, oring, victim
}

func exileLinkageViolations(gs *GameState) []string {
	var out []string
	for _, v := range RunAllInvariants(gs) {
		if strings.Contains(v.Name, "ExileLinkage") {
			out = append(out, v.Message)
		}
	}
	return out
}

func TestElimination_OwnerLeaves_ExileLinkageCleared(t *testing.T) {
	gs, oring, victim := elimLinkageFixture(t)
	gs.Seats[2].Lost = true
	HandleSeatElimination(gs, 2)

	if v := exileLinkageViolations(gs); len(v) > 0 {
		t.Errorf("ExileLinkageIntegrity after the exiled card's owner left: %v", v)
	}
	for _, c := range oring.LinkedExile {
		if c == victim {
			t.Errorf("O-Ring still lists the departed player's card in LinkedExile")
		}
	}
}

func TestElimination_ExilerLeaves_NoBrokenLinkage(t *testing.T) {
	gs, _, victim := elimLinkageFixture(t)
	gs.Seats[0].Lost = true
	HandleSeatElimination(gs, 0)

	if v := exileLinkageViolations(gs); len(v) > 0 {
		t.Errorf("ExileLinkageIntegrity after the exiler left: %v", v)
	}
	found := false
	for _, s := range gs.Seats {
		for _, c := range s.Exile {
			if c == victim {
				found = true
			}
		}
		for _, p := range s.Battlefield {
			if p.Card == victim {
				found = true
			}
		}
	}
	if !found {
		t.Errorf("the surviving owner's card vanished when the exiler left")
	}
}
