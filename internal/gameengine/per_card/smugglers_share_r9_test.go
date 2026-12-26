package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r9 g802: Smuggler's Share logged parsed_effect_residual at every
// end step and did nothing, though an opponent had fetched two lands and
// drawn two or more cards. 4 seats: only opponents count, and each
// opponent counts once per clause.
func TestSmugglersShareR9_DrawsAndTreasuresPerOpponent(t *testing.T) {
	gs := newGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 7, 2, "ending", "end"
	for i := range gs.Seats {
		for j := 0; j < 10; j++ {
			gs.Seats[i].Library = append(gs.Seats[i].Library, addCard(gs, i, "Island", "land"))
		}
	}
	addPerm(gs, 1, "Smuggler's Share", "enchantment")

	// Seat 2: two draws, a land played and a land fetched.
	gameengine.DrawN(gs, 2, 2, nil)
	for _, n := range []string{"Polluted Delta", "Island"} {
		gameengine.FirePermanentETBTriggers(gs, addPerm(gs, 2, n, "land"))
	}
	// Seat 3: two draws, one land.
	gameengine.DrawN(gs, 3, 2, nil)
	gameengine.FirePermanentETBTriggers(gs, addPerm(gs, 3, "Plains", "land"))
	// Seat 0: one draw, two lands.
	gameengine.DrawN(gs, 0, 1, nil)
	for _, n := range []string{"Windswept Heath", "Plains"} {
		gameengine.FirePermanentETBTriggers(gs, addPerm(gs, 0, n, "land"))
	}
	// Seat 1 itself draws two and has two lands: not an opponent.
	gameengine.DrawN(gs, 1, 2, nil)
	for _, n := range []string{"Forest", "Forest"} {
		gameengine.FirePermanentETBTriggers(gs, addPerm(gs, 1, n, "land"))
	}

	hand := len(gs.Seats[1].Hand)
	gameengine.FirePhaseTriggers(gs, "ending", "end")
	gameengine.DrainStack(gs)

	if got := len(gs.Seats[1].Hand) - hand; got != 2 {
		t.Fatalf("Smuggler's Share drew %d, want 2 (seats 2 and 3 drew two or more)", got)
	}
	treasures := 0
	for _, p := range gs.Seats[1].Battlefield {
		if p.IsToken() && p.Card.Name == "Treasure Token" {
			treasures++
		}
	}
	if treasures != 2 {
		t.Fatalf("Smuggler's Share made %d Treasures, want 2 (seats 0 and 2 had two lands enter)", treasures)
	}
}
