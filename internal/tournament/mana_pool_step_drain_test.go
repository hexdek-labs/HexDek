package tournament

// CR 106.4: "Each player's mana pool empties at the end of each step and
// phase." The turn runner used to empty pools only at the end step and the
// untap step, so mana made in upkeep or the draw step was still there in
// the main phase, and main-phase mana was still there in main phase 2
// (tape g58 #251-#264: three Swamps tapped in the draw step for a 2-mana
// Go for the Throat, the third mana spent in the main phase).

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// TestStepDrain_UpkeepAndMainFloatsEmpty seeds mana after the upkeep and
// after main phase 1 and reads the pool at the next hook (after the draw
// step, after combat). Both must be empty.
func TestStepDrain_UpkeepAndMainFloatsEmpty(t *testing.T) {
	gs := buildManaDrainGame(t)
	seat := gs.Seats[0]
	call := 0
	afterDraw, afterCombat := -1, -1
	TakeTurnWithHook(gs, func(gs *gameengine.GameState) {
		call++
		switch call {
		case 2: // end of upkeep
			gameengine.AddMana(gs, seat, "R", 3, "test ritual")
		case 3: // end of draw step
			afterDraw = seat.Mana.Total()
		case 4: // end of main phase 1
			gameengine.AddMana(gs, seat, "G", 2, "test ritual")
		case 5: // end of combat
			afterCombat = seat.Mana.Total()
		}
	})
	if call < 5 {
		t.Fatalf("hook ran %d times; turn ended early", call)
	}
	if afterDraw != 0 {
		t.Errorf("upkeep mana survived into the draw step: pool=%d after draw, want 0", afterDraw)
	}
	if afterCombat != 0 {
		t.Errorf("main-phase mana survived combat: pool=%d after combat, want 0", afterCombat)
	}
	if seat.ManaPool != seat.Mana.Total() {
		t.Errorf("legacy ManaPool %d out of sync with typed pool %d", seat.ManaPool, seat.Mana.Total())
	}
}

func addTestForest(gs *gameengine.GameState, seatIdx int) *gameengine.Permanent {
	p := &gameengine.Permanent{
		Card: &gameengine.Card{
			Name: "Forest", TypeLine: "Basic Land — Forest",
			Types: []string{"basic", "land", "forest"}, Owner: seatIdx,
		},
		Controller: seatIdx, Owner: seatIdx,
		Counters: map[string]int{}, Flags: map[string]int{},
		Timestamp: gs.NextTimestamp(),
	}
	gs.Seats[seatIdx].Battlefield = append(gs.Seats[seatIdx].Battlefield, p)
	return p
}

// TestStepDrain_SpeculativeLandTapReleased: the pilot floats its whole
// mana base; the part it never spends goes back to the lands (untapped)
// when the pool empties, rather than being lost with the lands left
// tapped. The spent part stays spent.
func TestStepDrain_SpeculativeLandTapReleased(t *testing.T) {
	gs := buildManaDrainGame(t)
	gs.Phase, gs.Step = "main", "precombat_main"
	seat := gs.Seats[0]
	lands := []*gameengine.Permanent{addTestForest(gs, 0), addTestForest(gs, 0), addTestForest(gs, 0)}

	tapAllManaSources(gs, seat)
	if seat.Mana.Total() != 3 {
		t.Fatalf("pre-condition: 3 Forests should float 3, got %d", seat.Mana.Total())
	}
	if !gameengine.PayGenericCost(gs, seat, 1, "test", "test", "test spell") {
		t.Fatal("pre-condition: paying 1 from the float failed")
	}

	gameengine.DrainAllPools(gs, gs.Phase, gs.Step)

	if seat.Mana.Total() != 0 || seat.ManaPool != 0 {
		t.Errorf("pool not empty after drain: typed=%d legacy=%d", seat.Mana.Total(), seat.ManaPool)
	}
	tapped := 0
	for _, l := range lands {
		if l.Tapped {
			tapped++
		}
	}
	if tapped != 1 {
		t.Errorf("%d Forests tapped after drain, want 1 (the one whose mana was spent)", tapped)
	}
}

// TestStepDrain_NonSpeculativeManaIsLost: mana that did not come from a
// recorded speculative tap (a ritual, a land tapped by a cost path) is
// simply lost, and no permanent untaps.
func TestStepDrain_NonSpeculativeManaIsLost(t *testing.T) {
	gs := buildManaDrainGame(t)
	gs.Phase, gs.Step = "main", "precombat_main"
	seat := gs.Seats[0]
	land := addTestForest(gs, 0)
	if !gameengine.TapLandForMana(gs, seat, land, nil) {
		t.Fatal("pre-condition: tapping the Forest failed")
	}
	gameengine.AddMana(gs, seat, "B", 3, "Dark Ritual")

	gameengine.DrainAllPools(gs, gs.Phase, gs.Step)

	if seat.Mana.Total() != 0 {
		t.Errorf("pool not empty after drain: %d", seat.Mana.Total())
	}
	if !land.Tapped {
		t.Error("a land tapped outside the speculative float must stay tapped")
	}
}
