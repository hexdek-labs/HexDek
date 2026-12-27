package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Counter target spell unless its controller pays {N}": the controller
// pays as a real player would, by tapping untapped mana sources, not only
// from floating mana (#1902 checked only the pool, so with an empty pool
// and three untapped Islands No More Lies was a hard counter). 4 seats;
// verbatim prod rows (counterUnlessRows).

func counterUnlessWithLands(t *testing.T, name string, x, islands int) (*GameState, *Card, []*Permanent) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(counterUnlessRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get(name)
	if ast == nil {
		t.Fatalf("no AST for %s", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(1902)), nil)
	gs.Turn, gs.Active = 5, 2
	gs.Phase, gs.Step = "main", "precombat_main"
	for i := range gs.Seats {
		gs.Seats[i].Library = []*Card{{Name: "Library Card", Owner: i}, {Name: "Library Card", Owner: i}}
	}
	var lands []*Permanent
	for i := 0; i < islands; i++ {
		lands = append(lands, addBattlefield(gs, 2, "Island", 0, 0, "land", "basic", "island"))
	}
	victim := &Card{Name: "Victim Bear", Owner: 2, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2, CMC: 2}
	gs.Stack = append(gs.Stack, &StackItem{ID: 1, Controller: 2, Card: victim})
	gs.Seats[2].ManaPool = 0
	spell := &Card{Name: name, AST: ast, Owner: 0, Types: []string{"instant"}, CMC: 2}
	gs.Stack = append(gs.Stack, &StackItem{ID: 2, Controller: 0, Card: spell, ChosenX: x, Effect: collectSpellEffect(spell)})
	DrainStack(gs)
	return gs, victim, lands
}

func TestCounterUnless_PaysFromUntappedSources(t *testing.T) {
	cases := []struct {
		name string
		x    int
		cost int
	}{
		{"No More Lies", 0, 3},
		{"Sage's Dousing", 0, 3},
		{"Divert Disaster", 0, 2},
		{"Syncopate", 2, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gs, victim, lands := counterUnlessWithLands(t, tc.name, tc.x, tc.cost)
			if !victimResolved(gs, victim) {
				t.Fatalf("%s countered the spell although its controller had %d untapped Islands for {%d}", tc.name, tc.cost, tc.cost)
			}
			tapped := 0
			for _, l := range lands {
				if l.Tapped {
					tapped++
				}
			}
			if tapped != tc.cost {
				t.Errorf("%d Islands tapped to pay {%d}", tapped, tc.cost)
			}

			// One source short: countered, and nothing is tapped for nothing.
			gs, victim, lands = counterUnlessWithLands(t, tc.name, tc.x, tc.cost-1)
			if victimResolved(gs, victim) {
				t.Errorf("%s: the spell resolved although its controller had only %d Islands for {%d}", tc.name, tc.cost-1, tc.cost)
			}
			for _, l := range lands {
				if l.Tapped {
					t.Errorf("an Island was tapped for an unaffordable unless cost")
					break
				}
			}
		})
	}
}
