package gameengine

import "testing"

// ProbeStaticText: the census asks whether a permanent's parsed_tail
// static makes the engine register a continuous effect.
func TestProbeStaticText(t *testing.T) {
	for _, tc := range []struct {
		text string
		want bool
	}{
		// mod_tail_conditional_keyword.go
		{"this creature has deathtouch as long as you control an artifact", true},
		{"this creature has hexproof unless it's attacking", true},
		{"this creature can't be blocked except by creatures with flying and an even number of letters", false},
	} {
		if got := ProbeStaticText(tc.text); got != tc.want {
			t.Errorf("ProbeStaticText(%q) = %v, want %v", tc.text, got, tc.want)
		}
	}
}
