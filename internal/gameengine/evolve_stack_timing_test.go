package gameengine

import "testing"

func TestEvolveStack_RespondBeforeCounterPlacement(t *testing.T) {
	for _, tc := range []struct {
		name   string
		power  int
		leaves bool
		want   int
	}{
		{name: "shrink the entrant", power: 1},
		{name: "entrant leaves as a 3/3", power: 3, leaves: true, want: 1},
		{name: "shrink then remove the entrant", power: 1, leaves: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gs := newKWCombatGame(t)
			evolver := addKWCombatBattlefieldWithKeyword(gs, 0, "Experiment One", 1, 1, "evolve", "creature")
			entrant := addKWCombatBattlefield(gs, 0, "Test Entrant", 3, 3, "creature")
			batch := BeginTriggerBatch(gs)

			FireEvolveTriggers(gs, 0, entrant)
			if len(gs.pendingTriggers) != 1 || evolver.Counters["+1/+1"] != 0 {
				t.Fatalf("evolve should be pending with zero counters, got %d pending and %d counters",
					len(gs.pendingTriggers), evolver.Counters["+1/+1"])
			}
			// A responding effect can change the entrant before evolve resolves.
			entrant.Card.BasePower, entrant.Card.BaseToughness = tc.power, tc.power
			gs.InvalidateCharacteristicsCache()
			if tc.leaves && !gs.removePermanent(entrant) {
				t.Fatal("entrant did not leave the battlefield")
			}
			EndTriggerBatch(gs, batch)
			if got := evolver.Counters["+1/+1"]; got != tc.want {
				t.Errorf("evolve added %d counters, want %d", got, tc.want)
			}
		})
	}
}
