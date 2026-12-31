package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// The shared fetchland handler searched the library itself and skipped
// Opposition Agent: an opponent's Agent did not exile the fetched land
// (CR 701.23 search; Opposition Agent's "they exile each card they find").
func fetchUnderAgent(t *testing.T, fetch, basic, basicType string) (*gameengine.GameState, *gameengine.Card) {
	t.Helper()
	gs := newGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 5, 0, "main", "precombat_main"
	agent := addPerm(gs, 1, "Opposition Agent", "creature")
	gameengine.InvokeETBHook(gs, agent)
	land := &gameengine.Card{Name: basic, Owner: 0, Types: []string{"basic", "land", basicType}}
	gs.Seats[0].Library = append(gs.Seats[0].Library, land)
	src := addPerm(gs, 0, fetch, "land")
	gameengine.InvokeActivatedHook(gs, src, 0, map[string]interface{}{})
	return gs, land
}

func fetchedLandExiled(t *testing.T, gs *gameengine.GameState, land *gameengine.Card) {
	t.Helper()
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == land {
			t.Fatalf("%s entered the battlefield; the Agent exiles it", land.Name)
		}
	}
	in := false
	for _, c := range gs.Seats[0].Exile {
		if c == land {
			in = true
		}
	}
	if !in {
		t.Fatalf("%s should be in its owner's exile", land.Name)
	}
	if g := gs.ZoneCastGrants[land]; g == nil || g.RequireController != 1 {
		t.Fatalf("the Agent's controller (seat 1) may play %s", land.Name)
	}
}

func TestFetchlandAgent_PollutedDelta(t *testing.T) {
	gs, land := fetchUnderAgent(t, "Polluted Delta", "Island", "island")
	fetchedLandExiled(t, gs, land)
}

// Sibling (not on the benchmark): Evolving Wilds.
func TestFetchlandAgent_EvolvingWilds(t *testing.T) {
	gs, land := fetchUnderAgent(t, "Evolving Wilds", "Plains", "plains")
	fetchedLandExiled(t, gs, land)
}
