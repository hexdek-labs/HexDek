package gameengine

import (
	"github.com/hexdek/hexdek/internal/gameast"
	"testing"
)

func TestAuditRemaining_WaterCrystalResidualGrouping(t *testing.T) {
	gs, src := millCountGame(t)
	gs.EventPolicy = EventLogFull
	addTestPerm(gs, 0, "The Water Crystal", "artifact")
	gs.Seats[0].Hand = []*Card{{Name: "Hand 1"}, {Name: "Hand 2"}, {Name: "Hand 3"}}
	raw := "each opponent mills cards equal to the number of cards in your hand"
	if !resolveMillCountResidual(gs, src, raw) {
		t.Fatal("residual clause not handled")
	}
	for i := 1; i < 4; i++ {
		if got := len(gs.Seats[i].Library); got != 33 {
			t.Errorf("seat %d library=%d, want 33", i, got)
		}
	}
	if got := len(gs.Seats[0].Library); got != 40 {
		t.Errorf("controller library=%d, want 40", got)
	}
	n := 0
	for _, e := range gs.EventLog {
		if e.Kind == "mill_batch" {
			n++
		}
	}
	if n != 1 {
		t.Errorf("mill_batch events=%d, want one simultaneous instruction", n)
	}
	gs.Seats[0].Hand = nil
	before := libSizes(gs)
	if !resolveMillCountResidual(gs, src, raw) {
		t.Fatal("zero count clause not handled")
	}
	if got := milledTotal(before, libSizes(gs)); got != 0 {
		t.Errorf("zero hand milled %d, want 0", got)
	}
}

func TestAuditRemaining_EachPlayerMillScopeAndCount(t *testing.T) {
	for _, tc := range []struct {
		raw       string
		handSizes []int
		want      []int
		batches   int
	}{
		{"each opponent mills two cards", nil, []int{0, 2, 2, 2}, 1},
		{"each player mills a card", nil, []int{1, 1, 1, 1}, 1},
		{"each other player mills 2 cards", nil, []int{0, 2, 2, 2}, 1},
		{"each opponent mills zero cards", nil, []int{0, 0, 0, 0}, 0},
		{"each opponent mills cards equal to the number of cards in their hand", []int{0, 0, 2, 3}, []int{0, 0, 2, 3}, 1},
		{"each opponent mills cards equal to the number of cards in your hand", []int{3, 0, 0, 0}, []int{0, 3, 3, 3}, 1},
	} {
		t.Run(tc.raw, func(t *testing.T) {
			gs, src := millCountGame(t)
			gs.EventPolicy = EventLogFull
			for i, n := range tc.handSizes {
				for j := 0; j < n; j++ {
					gs.Seats[i].Hand = append(gs.Seats[i].Hand, &Card{Name: "Hand", Owner: i})
				}
			}
			ResolveEffect(gs, src, &gameast.ModificationEffect{ModKind: "each_player_effect", Args: []interface{}{tc.raw}})
			for i, want := range tc.want {
				if got := 40 - len(gs.Seats[i].Library); got != want {
					t.Errorf("seat %d milled %d, want %d", i, got, want)
				}
			}
			batches := 0
			for _, e := range gs.EventLog {
				if e.Kind == "mill_batch" {
					batches++
				}
			}
			if batches != tc.batches {
				t.Errorf("batches=%d, want %d", batches, tc.batches)
			}
		})
	}
}

func TestAuditRemaining_UnsupportedEachMillDoesNotInventCount(t *testing.T) {
	gs, src := millCountGame(t)
	gs.EventPolicy = EventLogFull
	ResolveEffect(gs, src, &gameast.ModificationEffect{ModKind: "each_player_effect", Args: []interface{}{"each opponent mills cards equal to the number of unknown objects"}})
	for i, s := range gs.Seats {
		if len(s.Library) != 40 {
			t.Errorf("seat %d was incorrectly milled", i)
		}
	}
	found := false
	for _, e := range gs.EventLog {
		if e.Kind == "parser_gap" && e.Details["reason"] == "unhandled_each_player_mill" {
			found = true
		}
	}
	if !found {
		t.Error("unsupported mill should be reported, not treated as resolved")
	}
}

// Exercise the variable-count subject, not the separate fixed-count grammar.
func TestAuditRemaining_EachOtherPlayerVariableCount(t *testing.T) {
	gs, src := millCountGame(t)
	gs.EventPolicy = EventLogFull
	gs.Seats[0].Hand = []*Card{{Name: "Hand 1"}, {Name: "Hand 2"}, {Name: "Hand 3"}}
	subject := "each other player"
	if !resolveMillCountResidual(gs, src, subject+" mills cards equal to the number of cards in your hand") {
		t.Fatal("variable-count clause not handled")
	}
	for i, want := range []int{0, 3, 3, 3} {
		if got := 40 - len(gs.Seats[i].Library); got != want {
			t.Errorf("seat %d milled %d, want %d", i, got, want)
		}
	}
	batches := 0
	for _, e := range gs.EventLog {
		if e.Kind == "mill_batch" {
			batches++
		}
	}
	if batches != 1 {
		t.Errorf("mill batches=%d, want 1", batches)
	}
}
