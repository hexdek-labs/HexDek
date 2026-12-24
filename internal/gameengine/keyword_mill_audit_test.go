package gameengine

import (
	"github.com/hexdek/hexdek/internal/gameast"
	"testing"
)

func TestAuditRemaining_KeywordActionMill(t *testing.T) {
	gs := newTestGame(t, 2)
	gs.EventPolicy = EventLogFull
	addTestPerm(gs, 0, "The Water Crystal", "artifact")
	src := &Permanent{Card: &Card{Name: "Audit keyword mill", Owner: 1}, Controller: 1, Owner: 1}
	gs.Seats[1].Library = millLib(1, 10)
	ResolveEffect(gs, src, &gameast.ModificationEffect{ModKind: "keyword_action", Args: []interface{}{"mill 2"}})
	if got := len(gs.Seats[1].Graveyard); got != 6 {
		t.Errorf("graveyard=%d, want 2+4=6", got)
	}
	if got := gs.Seats[1].Turn.Milled; got != 6 {
		t.Errorf("turn mill count=%d, want 6", got)
	}
	n := 0
	for _, e := range gs.EventLog {
		if e.Kind == "mill_batch" {
			n++
		}
	}
	if n != 1 {
		t.Errorf("mill_batch events=%d, want 1", n)
	}
}

func TestAuditRemaining_KeywordActionMillCounts(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want int
	}{
		{"mill 0", 0}, {"mill zero cards", 0}, {"mill two cards", 6}, {"mill a card", 5},
	} {
		t.Run(tc.raw, func(t *testing.T) {
			gs := newTestGame(t, 2)
			gs.EventPolicy = EventLogFull
			addTestPerm(gs, 0, "The Water Crystal", "artifact")
			src := &Permanent{Card: &Card{Name: "Mill instruction", Owner: 1}, Controller: 1, Owner: 1}
			gs.Seats[1].Library = millLib(1, 10)
			ResolveEffect(gs, src, &gameast.ModificationEffect{ModKind: "keyword_action", Args: []interface{}{tc.raw}})
			if got := len(gs.Seats[1].Graveyard); got != tc.want {
				t.Errorf("milled %d, want %d", got, tc.want)
			}
			batches := 0
			for _, e := range gs.EventLog {
				if e.Kind == "mill_batch" {
					batches++
				}
			}
			wantBatches := 1
			if tc.want == 0 {
				wantBatches = 0
			}
			if batches != wantBatches {
				t.Errorf("batches %d, want %d", batches, wantBatches)
			}
		})
	}
}
