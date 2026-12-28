package astload

import "testing"

func TestCastTriggerTailEffectSplit(t *testing.T) {
	cases := map[string][2]string{
		"a spell, draw a card": {"draw a card", "a spell"},
		"an instant, sorcery, or wizard spell, put a charge counter on this artifact": {"put a charge counter on this artifact", "an instant, sorcery, or wizard spell"},
		"this card, you may have target creature get +1/+1 until end of turn":         {"you may have target creature get +1/+1 until end of turn", "this card"},
		"no comma here": {"", ""},
	}
	for in, want := range cases {
		body, obj := castTriggerTailEffect(in)
		if body != want[0] || obj != want[1] {
			t.Errorf("%q -> (%q, %q), want (%q, %q)", in, body, obj, want[0], want[1])
		}
	}
}
