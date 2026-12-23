package gameengine

import (
	"slices"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

func TestGroupedMill_OneEventForOrdinaryAndParsedInstructions(t *testing.T) {
	for _, path := range []string{"ordinary", "parsed"} {
		t.Run(path, func(t *testing.T) {
			gs := newTestGame(t, 4)
			gs.Active = 2
			gs.Seats[0].Library = millLib(0, 4)
			gs.Seats[1].Library = millLib(1, 1)
			gs.Seats[2].Library = millLib(2, 4)
			gs.Seats[2].Library[0].Types = []string{"land"}
			gs.Seats[3].Library = millLib(3, 4)
			src := &Permanent{Card: &Card{Name: "Mill spell"}, Controller: 0}

			previous := TriggerHook
			t.Cleanup(func() { TriggerHook = previous })
			calls := 0
			TriggerHook = func(g *GameState, event string, ctx map[string]interface{}) {
				if event != "cards_milled" {
					return
				}
				calls++
				if ctx["total"] != 5 || ctx["nonland_count"] != 4 || ctx["source_perm"] != src {
					t.Errorf("unexpected cards_milled payload: %v", ctx)
				}
				for seat, want := range []int{0, 1, 2, 2} {
					if got := len(g.Seats[seat].Graveyard); got != want {
						t.Errorf("observer saw seat %d mill %d cards, want %d", seat, got, want)
					}
				}
			}

			if path == "ordinary" {
				resolveMill(gs, src, &gameast.Mill{
					Count:  *gameast.NumInt(2),
					Target: gameast.Filter{Base: "opponent", Quantifier: "each"},
				})
			} else if !resolveResidualByText(gs, src, "each opponent mills two cards") {
				t.Fatal("expected the parsed mill instruction to be recognized")
			}

			if count := countEventsOfKind(gs, "mill_batch"); count != 1 || calls != 1 {
				t.Fatalf("got %d mill_batch events and %d observer calls, want one of each", count, calls)
			}
			for _, event := range gs.EventLog {
				if event.Kind == "mill_batch" {
					seats, _ := event.Details["seats"].([]int)
					if event.Amount != 5 || !slices.Equal(seats, []int{2, 3, 1}) {
						t.Errorf("unexpected grouped mill event: %+v", event)
					}
				}
			}
		})
	}
}

func TestGroupedMill_SeparateInstructionsAndEmptyLibrary(t *testing.T) {
	gs := newTestGame(t, 2)
	gs.Seats[1].Library = millLib(1, 2)
	src := &Permanent{Card: &Card{Name: "Mill spell"}, Controller: 0}
	mill := &gameast.Mill{
		Count:  *gameast.NumInt(1),
		Target: gameast.Filter{Base: "opponent", Quantifier: "each"},
	}
	for i := 0; i < 3; i++ {
		resolveMill(gs, src, mill)
	}
	if got := gs.Seats[1].Turn.Milled; got != 2 {
		t.Errorf("milled this turn = %d, want 2", got)
	}
	if got := countEventsOfKind(gs, "mill_batch"); got != 2 {
		t.Errorf("mill batch events = %d, want 2", got)
	}
}

func TestGroupedMill_CountsCardsRedirectedToExile(t *testing.T) {
	gs := newTestGame(t, 2)
	rip := addTestPerm(gs, 0, "Rest in Peace", "enchantment")
	RegisterRestInPeace(gs, rip)
	gs.Seats[1].Library = millLib(1, 1)
	src := &Permanent{Card: &Card{Name: "Mill spell"}, Controller: 0}

	resolveMill(gs, src, &gameast.Mill{
		Count:  *gameast.NumInt(1),
		Target: gameast.Filter{Base: "opponent", Quantifier: "each"},
	})
	seat := gs.Seats[1]
	if len(seat.Exile) != 1 || len(seat.Graveyard) != 0 || seat.Turn.Milled != 1 {
		t.Errorf("unexpected redirected mill: exile=%d, graveyard=%d, milled=%d",
			len(seat.Exile), len(seat.Graveyard), seat.Turn.Milled)
	}
	if got := countEventsOfKind(gs, "mill_batch"); got != 1 {
		t.Errorf("mill batch events = %d, want 1", got)
	}
}
