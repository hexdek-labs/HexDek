package per_card

import (
	"fmt"
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Maralen of the Mornsong: "At the beginning of each player's draw step,
// that player loses 3 life, searches their library for a card, puts it
// into their hand, then shuffles." The handler was registered on the
// upkeep, and Maralen, Fae Ascendant (an unrelated card) shared it.
func maralenGame(t *testing.T, name string) *gameengine.GameState {
	t.Helper()
	gs := newGame(t, 4)
	gs.Turn, gs.Active = 5, 2
	for i, s := range gs.Seats {
		s.Life = 40
		for j := 0; j < 5; j++ {
			s.Library = append(s.Library, &gameengine.Card{Name: fmt.Sprintf("Lib%d_%d", i, j), Owner: i, Types: []string{"sorcery"}, CMC: 2})
		}
	}
	p := &gameengine.Permanent{
		Card:       &gameengine.Card{Name: name, Owner: 3, Types: []string{"legendary", "creature", "elf", "wizard"}, BasePower: 2, BaseToughness: 3, CMC: 4},
		Controller: 3, Owner: 3, Timestamp: gs.NextTimestamp(),
		Flags: map[string]int{}, Counters: map[string]int{},
	}
	gs.Seats[3].Battlefield = append(gs.Seats[3].Battlefield, p)
	return gs
}

func maralenStep(gs *gameengine.GameState, step string) {
	gs.Phase, gs.Step = "beginning", step
	gameengine.FirePhaseTriggers(gs, "beginning", step)
	gameengine.DrainStack(gs)
}

func TestMaralen4P_DrawStepNotUpkeep(t *testing.T) {
	gs := maralenGame(t, "Maralen of the Mornsong")
	maralenStep(gs, "upkeep")
	if gs.Seats[2].Life != 40 {
		t.Fatalf("Maralen triggered in the upkeep (seat 2 at %d life)", gs.Seats[2].Life)
	}
	hand := len(gs.Seats[2].Hand)
	maralenStep(gs, "draw")
	for i, s := range gs.Seats {
		want := 40
		if i == 2 {
			want = 37
		}
		if s.Life != want {
			t.Fatalf("seat %d at %d life after seat 2's draw step, want %d", i, s.Life, want)
		}
	}
	if len(gs.Seats[2].Hand) != hand+1 {
		t.Fatalf("seat 2 hand %d, want %d (one tutored card)", len(gs.Seats[2].Hand), hand+1)
	}
}

func TestMaralen4P_FaeAscendantHasNoUpkeepDrain(t *testing.T) {
	gs := maralenGame(t, "Maralen, Fae Ascendant")
	maralenStep(gs, "upkeep")
	maralenStep(gs, "draw")
	for i, s := range gs.Seats {
		if s.Life != 40 {
			t.Fatalf("Maralen, Fae Ascendant drained seat %d to %d", i, s.Life)
		}
	}
}
