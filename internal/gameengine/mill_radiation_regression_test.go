package gameengine

import (
	"github.com/hexdek/hexdek/internal/gameast"
	"testing"
)

// Test the turn boundary with a nonzero active seat and mixed rad totals.
func TestRadMillFix_ActiveSeatOnly(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Active = 2
	for i, s := range gs.Seats {
		s.Library = millLib(i, 10)
		s.Flags["rad_counters"] = i + 1
	}
	FireRadCounterTriggers(gs)
	for i, s := range gs.Seats {
		want := 0
		rad := i + 1
		if i == 2 {
			want = 3
			rad = 0
		}
		if len(s.Graveyard) != want || len(s.Library) != 10-want || s.Flags["rad_counters"] != rad || s.Life != s.StartingLife-want {
			t.Fatalf("seat %d: gy=%d library=%d rad=%d life=%d", i, len(s.Graveyard), len(s.Library), s.Flags["rad_counters"], s.Life)
		}
	}
}

func TestRadMillFix_CrystalAndBruvacDuringRad(t *testing.T) {
	gs := newTestGame(t, 3)
	gs.Active = 1
	// Default timestamp order: Bruvac first; then Crystal. 2*2+4=8.
	addTestPerm(gs, 0, "Bruvac the Grandiloquent", "creature")
	addTestPerm(gs, 0, "The Water Crystal", "artifact")
	gs.Seats[1].Library = millLib(1, 12)
	gs.Seats[1].Library[0].Types = []string{"land"}
	gs.Seats[1].Flags["rad_counters"] = 2
	FireRadCounterTriggers(gs)
	s := gs.Seats[1]
	if len(s.Graveyard) != 8 || s.Life != s.StartingLife-7 || s.Flags["rad_counters"] != 0 {
		t.Fatalf("gy=%d life=%d rad=%d", len(s.Graveyard), s.Life, s.Flags["rad_counters"])
	}
}

type radMillChoiceHat struct {
	GreedyHatStub
	crystalFirst bool
	called       *int
}

func (h *radMillChoiceHat) OrderReplacements(_ *GameState, seat int, candidates []*ReplacementEffect) []*ReplacementEffect {
	if len(candidates) < 2 {
		return candidates
	}
	*h.called++
	if seat != 1 {
		panic("incorrect affected seat")
	}
	out := append([]*ReplacementEffect(nil), candidates...)
	want := "Bruvac the Grandiloquent"
	if h.crystalFirst {
		want = "The Water Crystal"
	}
	for i, c := range out {
		if c.SourcePerm.Card.DisplayName() == want {
			out[0], out[i] = out[i], out[0]
			break
		}
	}
	return out
}
func TestRadMillFix_AffectedPlayerChoosesReplacementOrder(t *testing.T) {
	for _, tc := range []struct {
		name         string
		crystalFirst bool
		want         int
	}{{"double_then_add", false, 8}, {"add_then_double", true, 12}} {
		t.Run(tc.name, func(t *testing.T) {
			gs := newTestGame(t, 2)
			addTestPerm(gs, 0, "Bruvac the Grandiloquent", "creature")
			addTestPerm(gs, 0, "The Water Crystal", "artifact")
			called := 0
			gs.Seats[1].Hat = &radMillChoiceHat{crystalFirst: tc.crystalFirst, called: &called}
			gs.Seats[1].Library = millLib(1, 30)
			ev := FireMillEvent(gs, 1, 2, nil)
			if ev.Count() != tc.want || called != 1 || len(ev.AppliedChain) != 2 {
				t.Fatalf("count=%d choice calls=%d chain=%d", ev.Count(), called, len(ev.AppliedChain))
			}
			for _, r := range ev.AppliedChain {
				if r.SourceName == "The Water Crystal" && r.Modification != ReplacementOpAdd {
					t.Fatalf("incorrect Crystal audit operation: %v", r.Modification)
				}
			}
			if got := len(MillCards(gs, 1, 2, nil, "mill")); got != tc.want {
				t.Fatalf("milled %d want %d", got, tc.want)
			}
		})
	}
}
func TestRadMillFix_StandardAndTailMill(t *testing.T) {
	gs := newTestGame(t, 3)
	crystal := addTestPerm(gs, 0, "The Water Crystal", "artifact")
	for i := range gs.Seats {
		gs.Seats[i].Library = millLib(i, 20)
	}
	resolveMill(gs, crystal, &gameast.Mill{Count: *gameast.NumInt(2), Target: gameast.Filter{Base: "opponent", Quantifier: "each"}})
	for i, s := range gs.Seats {
		want := 6
		if i == 0 {
			want = 0
		}
		if len(s.Graveyard) != want {
			t.Fatalf("AST seat %d gy=%d want %d", i, len(s.Graveyard), want)
		}
	}
	if !EachPlayerMillFromTail(gs, crystal, "each player mills two cards") {
		t.Fatal("tail not recognized")
	}
	for i, s := range gs.Seats {
		want := 12
		if i == 0 {
			want = 2
		}
		if len(s.Graveyard) != want {
			t.Fatalf("tail seat %d gy=%d want %d", i, len(s.Graveyard), want)
		}
	}
}
func TestRadMillFix_ZeroShortLibraryInactiveSource(t *testing.T) {
	gs := newTestGame(t, 2)
	crystal := addTestPerm(gs, 0, "The Water Crystal", "artifact")
	gs.Seats[1].Library = millLib(1, 3)
	resolveMill(gs, crystal, &gameast.Mill{Count: *gameast.NumInt(0), Target: gameast.Filter{Base: "opponent"}})
	if len(gs.Seats[1].Library) != 3 {
		t.Fatal("zero mill must not be increased")
	}
	crystal.PhasedOut = true
	if got := len(MillCards(gs, 1, 1, nil, "mill")); got != 1 {
		t.Fatalf("phased out Crystal: milled %d", got)
	}
	crystal.PhasedOut = false
	if got := len(MillCards(gs, 1, 2, nil, "mill")); got != 2 {
		t.Fatalf("short library: milled %d", got)
	}
	if gs.Seats[1].Lost {
		t.Fatal("empty library does not lose until a failed draw")
	}
}
func TestRadMillFix_MultipleCrystalCopiesAndSelfMill(t *testing.T) {
	gs := newTestGame(t, 3)
	addTestPerm(gs, 0, "The Water Crystal", "artifact")
	addTestPerm(gs, 0, "The Water Crystal", "artifact")
	addTestPerm(gs, 2, "The Water Crystal", "artifact")
	if n := FireMillEvent(gs, 1, 1, nil).Count(); n != 13 {
		t.Fatalf("all three effects applied once: %d", n)
	}
	if n := FireMillEvent(gs, 0, 1, nil).Count(); n != 5 {
		t.Fatalf("only opposing Crystal applies to controller's mill: %d", n)
	}
}
