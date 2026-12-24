package gameengine

import "testing"

func TestAuditRemaining_DrawEligibility(t *testing.T) {
	for _, tc := range []string{"ordinary", "phased_out", "face_down", "lost_abilities"} {
		t.Run(tc, func(t *testing.T) {
			gs := newFixtureGame(t)
			addLibrary(gs, 0, "Drawn card", "Extra card")
			p := drawPayoffBearer(gs, 0, "whenever you draw a card, you gain 1 life")
			p.Card.Types = []string{"creature"}
			gs.InvalidateCharacteristicsCache()
			switch tc {
			case "phased_out":
				p.PhasedOut = true
			case "face_down":
				if !TurnPermanentFaceDown(gs, p, "morph") || !IsFaceDown(p) {
					t.Fatal("fixture did not turn face down")
				}
			case "lost_abilities":
				hum := addBattlefield(gs, 1, "Humility", 0, 0, "enchantment")
				RegisterHumility(gs, hum)
				gs.InvalidateCharacteristicsCache()
				if !gs.HasLostAllAbilities(p) {
					t.Fatal("fixture did not remove abilities")
				}
			}
			before := gs.Seats[0].Life
			gs.drawOne(0)
			want := 0
			if tc == "ordinary" {
				want = 1
			}
			if got := gs.Seats[0].Life - before; got != want {
				t.Errorf("draw payoff life delta = %d, want %d", got, want)
			}
		})
	}
}
