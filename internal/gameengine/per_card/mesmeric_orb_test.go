package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestMesmericOrb_ActualUntaps(t *testing.T) {
	gs := newGame(t, 2)
	gs.Phase, gs.Step = "main", "precombat_main"
	orb := addPerm(gs, 0, "Mesmeric Orb", "artifact")
	permanent := addPerm(gs, 1, "Creature", "creature")
	permanent.Card.BasePower, permanent.Card.BaseToughness = 1, 1
	addLibrary(gs, 1, "Forest", "Island", "Swamp")

	gameengine.UntapPermanent(gs, permanent, "test")
	if len(gs.Seats[1].Graveyard) != 0 {
		t.Fatal("an already untapped permanent must not trigger Mesmeric Orb")
	}
	permanent.Tapped = true
	permanent.Counters["stun"] = 1
	gameengine.UntapPermanent(gs, permanent, "test")
	if !permanent.Tapped || len(gs.Seats[1].Graveyard) != 0 {
		t.Fatal("an untap replaced by removing a stun counter must not trigger Mesmeric Orb")
	}
	gameengine.UntapPermanent(gs, permanent, "test")
	if tapped, milled, library := permanent.Tapped, gs.Seats[1].Turn.Milled, len(gs.Seats[1].Library); tapped || milled != 1 || library != 2 {
		t.Fatalf("actual untap: tapped=%t, milled=%d, library=%d; want false, 1, 2", tapped, milled, library)
	}

	orb.PhasedOut = true
	permanent.Tapped = true
	gameengine.UntapPermanent(gs, permanent, "test")
	if got := gs.Seats[1].Turn.Milled; got != 1 {
		t.Fatalf("phased-out Orb changed mill count to %d, want 1", got)
	}
}

func TestMesmericOrb_UntapStepWaitsForUpkeep(t *testing.T) {
	gs := newGame(t, 2)
	gs.Active, gs.Phase, gs.Step = 1, "beginning", "untap"
	addPerm(gs, 0, "Mesmeric Orb", "artifact")
	first := addPerm(gs, 1, "First", "creature")
	first.Card.BasePower, first.Card.BaseToughness = 1, 1
	second := addPerm(gs, 1, "Second", "artifact")
	first.Tapped, second.Tapped = true, true
	addLibrary(gs, 1, "Forest", "Island", "Swamp")

	gameengine.UntapAll(gs, 1)
	if first.Tapped || second.Tapped {
		t.Fatal("both permanents must untap")
	}
	if len(gs.Stack) != 0 || len(gs.Seats[1].Graveyard) != 0 {
		t.Fatal("the Orb triggers must wait until upkeep")
	}
	gs.Step = "upkeep"
	gameengine.FirePhaseTriggers(gs, gs.Phase, gs.Step)
	seat := gs.Seats[1]
	if milled, library, graveyard := seat.Turn.Milled, len(seat.Library), len(seat.Graveyard); milled != 2 || library != 1 || graveyard != 2 {
		t.Fatalf("upkeep: milled=%d, library=%d, graveyard=%d; want 2, 1, 2", milled, library, graveyard)
	}
}
