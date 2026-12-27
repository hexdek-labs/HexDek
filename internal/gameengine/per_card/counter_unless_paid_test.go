package per_card

import "testing"

// "Counter target spell unless its controller pays {N}" per_card handlers
// (Mana Leak {3}, Quench {2}, Mana Tithe {1}): the controller now pays
// when able instead of being countered outright. 4 seats.
func TestCounterUnlessPaid_PerCard(t *testing.T) {
	for _, tc := range []struct {
		name string
		cost int
	}{{"Mana Leak", 3}, {"Quench", 2}, {"Mana Tithe", 1}} {
		t.Run(tc.name, func(t *testing.T) {
			gs := newGame(t, 4)
			opp := mrPushOppSpell(gs, "Bear", "creature")
			gs.Seats[1].ManaPool = tc.cost + 1
			mrResolve(gs, tc.name)
			if opp.Countered {
				t.Fatalf("%s countered the spell although its controller could pay %d", tc.name, tc.cost)
			}
			if gs.Seats[1].ManaPool != 1 {
				t.Errorf("controller's mana %d after paying, want 1", gs.Seats[1].ManaPool)
			}

			gs = newGame(t, 4)
			opp = mrPushOppSpell(gs, "Bear", "creature")
			gs.Seats[1].ManaPool = tc.cost - 1
			mrResolve(gs, tc.name)
			if !opp.Countered {
				t.Errorf("%s did not counter when its controller could not pay", tc.name)
			}
		})
	}
}
