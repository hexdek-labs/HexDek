package per_card

import "testing"

func TestWinter_AttackUsesSharedMill(t *testing.T) {
	gs := newGame(t, 2)
	winter := addPerm(gs, 0, "Winter, Cynical Opportunist", "creature")
	addLibrary(gs, 0, "A", "B", "C", "D")
	addLibrary(gs, 1, "Opponent's card")

	winterCynicalAttacks(gs, winter, map[string]interface{}{"attacker_perm": winter})

	if got := gs.Seats[0].Turn.Milled; got != 3 || len(gs.Seats[0].Library) != 1 {
		t.Fatalf("Winter's controller milled %d, want 3", got)
	}
	if len(gs.Seats[1].Library) != 1 {
		t.Fatal("Winter should only mill its controller")
	}
}
