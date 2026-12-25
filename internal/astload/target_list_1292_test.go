package astload

import "testing"

// #1292 — the target-list split only fires on a list of bare permanent
// types; anything qualified is left as the export wrote it.
func TestSplitTargetList(t *testing.T) {
	cases := []struct {
		body string
		want int
	}{
		{"target artifact, target creature, target enchantment, and target land", 4},
		{"up to one target artifact, up to one target creature, and up to one target land", 3},
		{"up to one target artifact, up to one target creature, up to one target enchantment, up to one target planeswalker, and/or up to one target land", 5},
		{"target creature and target land", 2},
		{"up to one target planeswalker and up to one target artifact", 2},
		{"target creature", 0},
		{"target creature an opponent controls and target land", 0},
		{"target nonland permanent and target land", 0},
		{"target artifact, up to one target creature, and target land", 0},
		{"target creature and each land", 0},
	}
	for _, tc := range cases {
		types, ok := splitTargetList(tc.body)
		if tc.want == 0 {
			if ok {
				t.Errorf("%q: split into %v, want left alone", tc.body, types)
			}
			continue
		}
		if !ok || len(types) != tc.want {
			t.Errorf("%q: got %v (ok=%v), want %d types", tc.body, types, ok, tc.want)
		}
	}
}
