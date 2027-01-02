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

// The estimate was the sum over every opponent, as if all of them attacked
// us with everything; late in a four-player game that always exceeded our
// life, so the guard kept nothing home (MAS full games same-035 turn 52:
// Thrasios attacked and Void Winnower's 11 killed its controller at 11).
// Here the three opponents together would kill us even with both 2/2s
// home, but the worst one alone (four 2/2s) does not.
func TestCrackBack_WorstSingleOpponent(t *testing.T) {
	gs, legal := crackBackGame(t, 5)
	mk := func(seat int) {
		gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, &gameengine.Permanent{
			Card:       &gameengine.Card{Name: "Grizzly Bears", Owner: seat, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2},
			Controller: seat, Owner: seat, Flags: map[string]int{}, Counters: map[string]int{}})
	}
	for _, s := range []int{2, 3} {
		for i := 0; i < 4; i++ {
			mk(s)
		}
	}
	if got := keepCounterattackBlockers(gs, 0, legal); len(got) != 0 {
		t.Fatalf("both 2/2s stay home: the worst opponent's four 2/2s deal 4 at 5 life with both blocking, 6 with one; got %d attackers", len(got))
	}
}

// Under a lethal threat even with everything home, a chip attacker still
// stays back to block: opponents rarely swing with everything (MAS full
// games same-151 turn 31: a lone 1/1 attacked at 9 life into 31 power,
// then died to 1 damage it could have blocked).
func TestCrackBack_LethalThreatKeepsTheChipAttackerHome(t *testing.T) {
	gs, legal := crackBackGame(t, 3)
	for i := 0; i < 3; i++ {
		gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, &gameengine.Permanent{
			Card:       &gameengine.Card{Name: "Craw Wurm", Owner: 1, Types: []string{"creature"}, BasePower: 6, BaseToughness: 4},
			Controller: 1, Owner: 1, Flags: map[string]int{}, Counters: map[string]int{}})
	}
	if got := keepCounterattackBlockers(gs, 0, legal); len(got) != 0 {
		t.Fatalf("3 life against 24 power: both 2/2s stay home to block, got %d attackers", len(got))
	}
}
