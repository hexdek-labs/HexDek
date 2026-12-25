package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1399: Tormod, the Desecrator made one Zombie per card leaving the
// graveyard (Varina exiling two cards made two). "One or more cards leave
// your graveyard" is one trigger for cards leaving together; the Zombie
// enters tapped and is black.
func TestTormod_OneTappedZombiePerGroup(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	addCombatSource(gs, 0, "Tormod, the Desecrator")
	a := &gameengine.Card{Name: "A", Owner: 0, Types: []string{"creature"}}
	b := &gameengine.Card{Name: "B", Owner: 0, Types: []string{"instant"}}
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, a, b)

	zombies := func() []*gameengine.Permanent {
		var out []*gameengine.Permanent
		for _, p := range gs.Seats[0].Battlefield {
			if p.IsToken() && p.Card != nil && p.Card.Name == "Zombie" {
				out = append(out, p)
			}
		}
		return out
	}
	gameengine.MoveCard(gs, a, 0, "graveyard", "exile", "test")
	gameengine.MoveCard(gs, b, 0, "graveyard", "exile", "test")
	gameengine.PriorityRound(gs)
	gameengine.DrainStack(gs)

	z := zombies()
	if len(z) != 1 {
		t.Fatalf("%d Zombies for two cards leaving together, want 1", len(z))
	}
	if !z[0].Tapped {
		t.Error("the Zombie should enter tapped")
	}
}
