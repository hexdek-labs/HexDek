package astload

import "testing"

// #1290 (remainder): the counted phrase is read from the effect's own
// clause, with its multiplier, and cut where the next clause starts.
func TestVarCountScaling(t *testing.T) {
	cases := []struct {
		raw, verb string
		mult      int
		phrase    string // "" = no binding
	}{
		{"you gain 1 life for each creature you control", "gain", 1, "creature you control"},
		{"at the beginning of your upkeep, you gain 2 life for each shrine you control", "gain", 2, "shrine you control"},
		{"when this creature enters, each opponent loses x life and you gain x life, where x is the number of creatures in your party", "gain", 1, "the number of creatures in your party"},
		{"draw a card for each creature you control", "draw", 1, "creature you control"},
		{"−3: draw cards equal to the greatest power among creatures you control", "draw", 1, "the greatest power among creatures you control"},
		{"~ deals damage to target creature or planeswalker equal to twice the number of equipment you control", "damage", 2, "number of equipment you control"},
		{"when this creature enters, you gain 2 life for each black and/or red creature target opponent controls", "gain", 2, "black and/or red creature target opponent controls"},
		// The draw's own clause has no count: the gain's "for each" is not borrowed.
		{"you gain 2 life for each creature you control and draw a card", "draw", 0, ""},
		// The phrase stops at the next clause.
		{"you gain 1 life for each creature you control and each opponent loses 1 life", "gain", 1, "creature you control"},
	}
	for _, c := range cases {
		sa := varCountScaling(c.raw, c.verb)
		if c.phrase == "" {
			if sa != nil {
				t.Errorf("%q (%s): bound %v, want nothing", c.raw, c.verb, sa.Args)
			}
			continue
		}
		if sa == nil || sa.ScalingKind != "count_phrase" || len(sa.Args) != 2 {
			t.Errorf("%q (%s): got %+v, want count_phrase", c.raw, c.verb, sa)
			continue
		}
		if sa.Args[0] != c.mult || sa.Args[1] != c.phrase {
			t.Errorf("%q (%s): got (%v, %q), want (%d, %q)", c.raw, c.verb, sa.Args[0], sa.Args[1], c.mult, c.phrase)
		}
	}
	if sa := varCountScaling("when this creature enters, discard your hand, then draw three cards", "discard"); sa == nil || sa.ScalingKind != "whole_hand" {
		t.Errorf("discard your hand: got %+v, want whole_hand", sa)
	}
}
