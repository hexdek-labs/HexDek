package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// The Welder's targets are chosen on activation. The handler ignored them
// and picked its own pair, refusing any swap that helps an opponent, so a
// declared "their Sol Ring for their Wurmcoil Engine" did nothing.
func welderTargetsBoard(t *testing.T) (*gameengine.GameState, *gameengine.Permanent, *gameengine.Permanent, *gameengine.Card) {
	gs, welder := goblinWelderGame(t)
	ring := addPerm(gs, 1, "Sol Ring", "artifact")
	ring.Card.CMC = 1
	wurm := &gameengine.Card{Name: "Wurmcoil Engine", Owner: 1, Types: []string{"artifact", "creature"}, CMC: 6,
		ManaCostString: "{6}", BasePower: 6, BaseToughness: 6}
	gs.Seats[1].Graveyard = append(gs.Seats[1].Graveyard, wurm)
	return gs, welder, ring, wurm
}

func TestGoblinWelder_DeclaredTargetsOnAnOpponent(t *testing.T) {
	gs, welder, ring, wurm := welderTargetsBoard(t)
	ts := []gameengine.Target{
		{Kind: gameengine.TargetKindPermanent, Permanent: ring, Seat: 1},
		{Kind: gameengine.TargetKindCard, Card: wurm, Seat: 1, Zone: "graveyard"},
	}
	gameengine.InvokeActivatedHook(gs, welder, 0, map[string]interface{}{"targets": ts})
	wurmBack, ringGone := false, true
	for _, p := range gs.Seats[1].Battlefield {
		if p.Card == wurm {
			wurmBack = true
		}
		if p == ring {
			ringGone = false
		}
	}
	if !wurmBack || !ringGone {
		t.Fatalf("seat 1 sacrifices Sol Ring and returns Wurmcoil: wurm back=%v ring gone=%v", wurmBack, ringGone)
	}
}

// The graveyard target left before resolution: neither half happens.
func TestGoblinWelder_IllegalTargetDoesNothing(t *testing.T) {
	gs, welder, ring, wurm := welderTargetsBoard(t)
	gs.Seats[1].Graveyard = nil
	gs.Seats[1].Exile = append(gs.Seats[1].Exile, wurm)
	ts := []gameengine.Target{
		{Kind: gameengine.TargetKindPermanent, Permanent: ring, Seat: 1},
		{Kind: gameengine.TargetKindCard, Card: wurm, Seat: 1, Zone: "graveyard"},
	}
	gameengine.InvokeActivatedHook(gs, welder, 0, map[string]interface{}{"targets": ts})
	still := false
	for _, p := range gs.Seats[1].Battlefield {
		if p == ring {
			still = true
		}
	}
	if !still {
		t.Fatal("with the graveyard target gone, Sol Ring is not sacrificed")
	}
}
