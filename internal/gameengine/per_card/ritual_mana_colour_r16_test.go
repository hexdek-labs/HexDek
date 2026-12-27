package per_card

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r16 g1506: per_card mana handlers that did `ManaPool += n` +
// SyncManaAfterAdd credited ANY-colour mana. Each now adds its printed
// colour. 4 seats; the controller is seat 2.

func ritualSeat() (*gameengine.GameState, *gameengine.Seat) {
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(16)), nil)
	gs.Active = 2
	return gs, gs.Seats[2]
}

func TestRitualColour_SpellRituals(t *testing.T) {
	cases := []struct {
		name    string
		resolve func(*gameengine.GameState, *gameengine.StackItem)
		color   string
		n       int
	}{
		{"Dark Ritual", darkRitualResolve, "B", 3},
		{"Pyretic Ritual", pyreticRitualResolve, "R", 3},
		{"Cabal Ritual", cabalRitualResolve, "B", 3},
	}
	for _, c := range cases {
		gs, seat := ritualSeat()
		c.resolve(gs, &gameengine.StackItem{Controller: 2, Card: &gameengine.Card{Name: c.name, Owner: 2}})
		p := gameengine.EnsureTypedPool(seat)
		got := map[string]int{"W": p.W, "U": p.U, "B": p.B, "R": p.R, "G": p.G, "C": p.C}[c.color]
		if got != c.n || p.Any != 0 || p.Total() != c.n {
			t.Errorf("%s: pool %s=%d any=%d total=%d, want %d %s", c.name, c.color, got, p.Any, p.Total(), c.n, c.color)
		}
	}
}

func TestRitualColour_ManaCryptAndSolRingAreColorless(t *testing.T) {
	for _, c := range []struct {
		name     string
		activate func(*gameengine.GameState, *gameengine.Permanent, int, map[string]interface{})
		n        int
	}{
		{"Mana Crypt", manaCryptActivate, 2},
		{"Sol Ring", solRingActivate, 2},
		{"Mana Vault", manaVaultActivate, 3},
	} {
		gs, seat := ritualSeat()
		src := &gameengine.Permanent{Card: &gameengine.Card{Name: c.name, Owner: 2, Types: []string{"artifact"}}, Controller: 2, Owner: 2,
			Counters: map[string]int{}, Flags: map[string]int{}}
		seat.Battlefield = append(seat.Battlefield, src)
		c.activate(gs, src, 0, nil)
		p := gameengine.EnsureTypedPool(seat)
		if p.C != c.n || p.Any != 0 {
			t.Errorf("%s: pool C=%d any=%d, want %d colorless", c.name, p.C, p.Any, c.n)
		}
	}
}
