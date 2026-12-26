package gameast

import "testing"

func TestCardFindings_GristCharacteristicShape(t *testing.T) {
	for _, raw := range []string{
		"As long as Grist isn't on the battlefield, it's a 1/1 Insect creature in addition to its other types.",
		"as long as ~ isn't on the battlefield, it's a 1/1 insect creature in addition to its other types",
	} {
		r, ok := ParseOutsideBattlefieldCreatureRule("Grist, the Hunger Tide", raw)
		if !ok || r.Power != 1 || r.Toughness != 1 || r.Subtype != "insect" {
			t.Fatalf("did not recover exact shape: %q", raw)
		}
	}
	for _, raw := range []string{
		"As long as Other isn't on the battlefield, it's a 1/1 Insect creature in addition to its other types.",
		"As long as Grist is on the battlefield, it's a 1/1 Insect creature in addition to its other types.",
		"As long as Grist isn't on the battlefield, it's a 1/1 Insect creature.",
	} {
		if _, ok := ParseOutsideBattlefieldCreatureRule("Grist, the Hunger Tide", raw); ok {
			t.Errorf("incorrectly recovered unrelated shape: %q", raw)
		}
	}
}
