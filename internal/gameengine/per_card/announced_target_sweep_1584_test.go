package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1584 leftovers (tape r10 g905: Vandalblast destroyed a different
// artifact from the one it targeted). Each test announces what the policy
// pick would NOT choose, across 4 seats.

func TestAnnouncedTargetSweep1584_Vandalblast(t *testing.T) {
	gs := newGame(t, 4)
	rock := addPerm(gs, 2, "Sol Ring", "artifact") // the policy's favourite
	rock.Card.CMC = 1
	statue := addPerm(gs, 3, "Darksteel Forge", "artifact")
	statue.Card.CMC = 9
	vandalblastResolve(gs, spellItem(0, "Vandalblast", statue))
	if sweepOnBF(gs, statue) {
		t.Fatal("Vandalblast didn't destroy its announced artifact")
	}
	if !sweepOnBF(gs, rock) {
		t.Fatal("Vandalblast destroyed an artifact it didn't target")
	}
}

func TestAnnouncedTargetSweep1584_PyroblastPermanent(t *testing.T) {
	gs := newGame(t, 4)
	first := addPerm(gs, 1, "Delver of Secrets", "creature") // first blue found
	first.Card.Colors = []string{"U"}
	aimed := addPerm(gs, 3, "Rhystic Study", "enchantment")
	aimed.Card.Colors = []string{"U"}
	pyroblastResolve(gs, spellItem(0, "Pyroblast", aimed))
	if sweepOnBF(gs, aimed) || !sweepOnBF(gs, first) {
		t.Fatalf("Pyroblast destroyed the wrong permanent (aimed gone=%v, other present=%v)",
			!sweepOnBF(gs, aimed), sweepOnBF(gs, first))
	}
	// Aimed at a non-blue permanent: nothing happens.
	red := addPerm(gs, 2, "Goblin Guide", "creature")
	red.Card.Colors = []string{"R"}
	pyroblastResolve(gs, spellItem(0, "Pyroblast", red))
	if !sweepOnBF(gs, red) || !sweepOnBF(gs, first) {
		t.Fatal("Pyroblast aimed at a non-blue permanent destroyed something")
	}
}

func TestAnnouncedTargetSweep1584_RakdosCharm(t *testing.T) {
	gs := newGame(t, 4)
	art := addPerm(gs, 1, "Sol Ring", "artifact")
	art.Card.CMC = 1
	for i := 0; i < 3; i++ {
		gs.Seats[3].Graveyard = append(gs.Seats[3].Graveyard, addCard(gs, 3, "Gravecard", "creature"))
	}
	item := spellItem(0, "Rakdos Charm", nil)
	item.Targets = []gameengine.Target{{Kind: gameengine.TargetKindSeat, Seat: 3}}
	rakdosCharmResolve(gs, item)
	if len(gs.Seats[3].Graveyard) != 0 {
		t.Fatalf("Rakdos Charm aimed at seat 3's graveyard left %d cards", len(gs.Seats[3].Graveyard))
	}
	if !sweepOnBF(gs, art) {
		t.Fatal("Rakdos Charm aimed at a graveyard destroyed an artifact")
	}
}
