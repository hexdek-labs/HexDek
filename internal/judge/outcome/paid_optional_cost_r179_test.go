package outcome

import "testing"

// paid_optional_cost_r179_test.go — unit coverage for the cost-delta
// model. The end-to-end proof is the judge gate itself going 5 NEW
// fingerprints -> PASS, but these pin the individual shapes so a future
// regex edit fails here rather than in CI.

func newDeltas(n int) []*Delta {
	out := make([]*Delta, n)
	for i := range out {
		out[i] = &Delta{
			LifeBySeat:      map[int]int{},
			HandBySeat:      map[int]int{},
			LibraryBySeat:   map[int]int{},
			GraveyardBySeat: map[int]int{},
		}
	}
	return out
}

func TestR179_DiscardCostMovesHandToGraveyard(t *testing.T) {
	ds := newDeltas(1)
	if !applyOptionalCostDelta(ds, "discard a card") {
		t.Fatal("discard cost reported unmodellable")
	}
	if ds[0].HandBySeat[0] != -1 || ds[0].GraveyardBySeat[0] != 1 {
		t.Errorf("hand=%d gy=%d, want -1 and +1", ds[0].HandBySeat[0], ds[0].GraveyardBySeat[0])
	}
}

func TestR179_DrawCostMovesLibraryToHand(t *testing.T) {
	ds := newDeltas(1)
	if !applyOptionalCostDelta(ds, "draw a card") {
		t.Fatal("draw cost reported unmodellable")
	}
	if ds[0].HandBySeat[0] != 1 || ds[0].LibraryBySeat[0] != -1 {
		t.Errorf("hand=%d lib=%d, want +1 and -1", ds[0].HandBySeat[0], ds[0].LibraryBySeat[0])
	}
}

func TestR179_WordAndDigitCountsBothParse(t *testing.T) {
	for _, tc := range []struct {
		text string
		want int
	}{
		{"discard two cards", -2},
		{"discard three cards", -3},
		{"discard 2 cards", -2},
	} {
		ds := newDeltas(1)
		if !applyOptionalCostDelta(ds, tc.text) {
			t.Fatalf("%q reported unmodellable", tc.text)
		}
		if got := ds[0].HandBySeat[0]; got != tc.want {
			t.Errorf("%q: hand=%d, want %d", tc.text, got, tc.want)
		}
	}
}

func TestR179_PayLifeCost(t *testing.T) {
	ds := newDeltas(1)
	if !applyOptionalCostDelta(ds, "pay 3 life") {
		t.Fatal("pay-life cost reported unmodellable")
	}
	if ds[0].LifeBySeat[0] != -3 {
		t.Errorf("life=%d, want -3", ds[0].LifeBySeat[0])
	}
}

// A mana cost is handled but moves no tracked zone — distinct from
// "unmodellable", which must leave the expectation alone.
func TestR179_ManaCostIsHandledWithNoDelta(t *testing.T) {
	ds := newDeltas(1)
	if !applyOptionalCostDelta(ds, "pay {2}") {
		t.Fatal("mana cost should be handled")
	}
	if !ds[0].IsZero() {
		t.Errorf("mana cost moved a tracked zone: %s", ds[0].String())
	}
}

// THE GUARD. An unreadable cost must report false and leave every delta
// untouched. Inventing a delta would make the gate confidently wrong
// instead of visibly incomplete, which is strictly worse.
func TestR179_UnmodellableCostLeavesDeltasUntouched(t *testing.T) {
	for _, text := range []string{
		"sacrifice a creature",
		"exile a card from your graveyard",
		"tap an untapped creature you control",
		"",
		"discard your hand",
	} {
		ds := newDeltas(1)
		if applyOptionalCostDelta(ds, text) {
			t.Errorf("%q reported as modelled", text)
		}
		if !ds[0].IsZero() {
			t.Errorf("%q mutated the delta despite being unmodellable: %s", text, ds[0].String())
		}
	}
}

// The cost applies to EVERY delta in the branch set, not just the first —
// a payoff that itself branches (a set-valued leaf) produces several.
func TestR179_CostAppliesToEveryDeltaInTheSet(t *testing.T) {
	ds := newDeltas(3)
	if !applyOptionalCostDelta(ds, "discard a card") {
		t.Fatal("unmodellable")
	}
	for i, d := range ds {
		if d.HandBySeat[0] != -1 || d.GraveyardBySeat[0] != 1 {
			t.Errorf("delta %d not updated: %s", i, d.String())
		}
	}
}
