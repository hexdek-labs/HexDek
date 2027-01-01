package tournament

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// A repeatable activation that keeps making progress stopped after two:
// the main-phase cap (two per permanent) and the Hat's UCB1 score, which
// falls each time the same activation is chosen. MAS decision board
// new-ballista-three: Walking Ballista with three counters, three
// opponents on 1 life, and only two were shot. Sibling off the benchmark:
// Triskelion ("Remove a +1/+1 counter from Triskelion: It deals 1 damage
// to any target"). Four seats.
func TestActivationLoopProgress_ShootsEveryOpponent(t *testing.T) {
	gs := gameengine.NewGameStateSeeded(4, 2187, nil)
	gs.Active, gs.Phase, gs.Step, gs.Turn = 0, "main", "precombat_main", 12
	for i := range gs.Seats {
		gs.Seats[i].Hat = hat.NewYggdrasilHatWithNoise(nil, 50, 0)
	}
	one := 1
	ping := &gameast.Activated{
		Cost:   gameast.Cost{RemoveCountersN: &one, RemoveCountersKnd: "+1/+1"},
		Effect: &gameast.Damage{Amount: *gameast.NumInt(1), Target: gameast.Filter{Base: "target", Quantifier: "any"}},
	}
	tri := &gameengine.Permanent{Card: &gameengine.Card{Name: "Triskelion", Owner: 0, Types: []string{"artifact", "creature"},
		BasePower: 1, BaseToughness: 1, AST: &gameast.CardAST{Abilities: []gameast.Ability{ping}}},
		Owner: 0, Controller: 0, Counters: map[string]int{"+1/+1": 3}, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = []*gameengine.Permanent{tri}
	for s := 1; s < 4; s++ {
		gs.Seats[s].Life = 1
		gs.Seats[s].Battlefield = []*gameengine.Permanent{{Card: &gameengine.Card{Name: "Colossal Dreadmaw", Owner: s,
			Types: []string{"creature"}, BasePower: 6, BaseToughness: 6}, Owner: s, Controller: s}}
	}
	RunMainPhase(gs, 0, true)
	for s := 1; s < 4; s++ {
		if !gs.Seats[s].Lost {
			t.Errorf("seat %d (1 life) is still in: Triskelion has a counter for each opponent", s)
		}
	}
}
