package hat

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// MAS full games (left_open): a player sent the creatures it needed on
// defense and died to a counterattack they could have blocked. Four seats:
// seat 0 on 5 life with two 2/2s; seat 1 has two 3/3s; seats 2 and 3 are
// open. Both 2/2s attacking leaves 6 damage coming back; one kept home
// cuts it to 3.
func crackBackGame(t *testing.T, life int) (*gameengine.GameState, []*gameengine.Permanent) {
	t.Helper()
	gs := newTestGame(t, 4)
	gs.Active, gs.Phase, gs.Step, gs.Turn = 0, "combat", "declare_attackers", 12
	lives := []int{life, 30, 40, 40}
	for i := range gs.Seats {
		gs.Seats[i].Life = lives[i]
	}
	mk := func(seat int, name string, p, tg int) *gameengine.Permanent {
		perm := &gameengine.Permanent{Card: &gameengine.Card{Name: name, Owner: seat, Types: []string{"creature"}, BasePower: p, BaseToughness: tg},
			Controller: seat, Owner: seat, Flags: map[string]int{}, Counters: map[string]int{}}
		gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, perm)
		return perm
	}
	a := []*gameengine.Permanent{mk(0, "Grizzly Bears", 2, 2), mk(0, "Grizzly Bears", 2, 2)}
	mk(1, "Hill Giant", 3, 3)
	mk(1, "Hill Giant", 3, 3)
	return gs, a
}

func TestCrackBack_KeepsABlockerHome(t *testing.T) {
	gs, legal := crackBackGame(t, 5)
	got := NewYggdrasilHatWithNoise(nil, 50, 0).ChooseAttackers(gs, 0, legal)
	if len(got) != 1 {
		t.Fatalf("one 2/2 attacks and one stays home to block (6 damage back at 5 life), got %d attackers", len(got))
	}
}

// At 40 life the counterattack is not lethal: both attack.
func TestCrackBack_SafeLifeAttacksWithAll(t *testing.T) {
	gs, legal := crackBackGame(t, 40)
	if got := keepCounterattackBlockers(gs, 0, legal); len(got) != 2 {
		t.Fatalf("not lethal: both attack, got %d", len(got))
	}
}
