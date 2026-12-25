package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1399: Dread Summons did nothing (two "<per-card:...>" placeholders and
// no handler). X=3: each player mills 3; one tapped 2/2 Zombie per
// creature card milled.
func TestDreadSummons_EachPlayerMillsXAndMakesZombies(t *testing.T) {
	gs := newGame(t, 2)
	for s := 0; s < 2; s++ {
		gs.Seats[s].Library = []*gameengine.Card{
			{Name: "Bear", Owner: s, Types: []string{"creature"}},
			{Name: "Island", Owner: s, Types: []string{"land"}},
			{Name: "Elf", Owner: s, Types: []string{"creature"}},
			{Name: "Kept", Owner: s, Types: []string{"creature"}},
		}
	}
	card := addCard(gs, 0, "Dread Summons", "sorcery")
	gameengine.InvokeResolveHook(gs, &gameengine.StackItem{Controller: 0, Card: card, ChosenX: 3})

	for s := 0; s < 2; s++ {
		if got := len(gs.Seats[s].Library); got != 1 {
			t.Errorf("seat %d library %d after milling 3 of 4, want 1", s, got)
		}
	}
	zombies := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() && p.Card != nil && p.Card.Name == "Zombie" {
			zombies++
			if !p.Tapped {
				t.Error("the Zombie should enter tapped")
			}
		}
	}
	if zombies != 4 {
		t.Errorf("%d Zombies for 4 creature cards milled, want 4", zombies)
	}
}
