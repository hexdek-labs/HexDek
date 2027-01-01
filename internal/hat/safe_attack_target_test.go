package hat

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Yggdrasil kept an attacker because some opponent could not block it to
// death, then aimed it at one who could. From a recorded MAS game
// (same-035, turn 24): seat 2's 1/1 went at seat 1 (18 life, untapped 1/3
// and 3/3) and died to the 3/3 for no damage and no kill, while seat 3 had
// only a 1/1 to block with (MAS full games: bad_attack). Seat 1 is also
// the biggest threat here (tapped 6/6s), which is what drew the attack.
// Four seats.
func safeTargetGame(t *testing.T) (*gameengine.GameState, *gameengine.Permanent) {
	t.Helper()
	gs := newTestGame(t, 4)
	gs.Active, gs.Phase, gs.Step, gs.Turn = 2, "combat", "declare_attackers", 24
	lives := []int{35, 18, 30, 31}
	for i := range gs.Seats {
		gs.Seats[i].Life = lives[i]
	}
	mk := func(seat int, name string, p, tg int, tapped bool) *gameengine.Permanent {
		perm := &gameengine.Permanent{Card: &gameengine.Card{Name: name, Owner: seat, Types: []string{"creature"}, BasePower: p, BaseToughness: tg},
			Controller: seat, Owner: seat, Tapped: tapped, Flags: map[string]int{}, Counters: map[string]int{}}
		gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, perm)
		return perm
	}
	mk(0, "Weathered Wayfarer", 1, 1, true)
	mk(0, "Archon of Emeria", 2, 3, true)
	mk(0, "Tayam, Luminous Enigma", 3, 3, false)
	mk(1, "Hashaton, Scarab's Fist", 1, 3, false)
	mk(1, "Gran-Gran", 1, 2, true)
	mk(1, "Subtlety", 3, 3, true)
	mk(1, "Phyrexian Censor", 3, 3, false)
	for i := 0; i < 4; i++ {
		mk(1, "Big Threat", 6, 6, true)
	}
	mk(2, "The Cabbage Merchant", 2, 2, false)
	atk := mk(2, "Esper Sentinel", 1, 1, false)
	mk(3, "Esper Sentinel", 1, 1, false)
	return gs, atk
}

func TestSafeAttackTarget_NotIntoTheKiller(t *testing.T) {
	gs, atk := safeTargetGame(t)
	h := NewYggdrasilHatWithNoise(nil, 50, 0)
	if d := h.ChooseAttackTarget(gs, 2, atk, []int{0, 1, 3}); d != 3 {
		t.Fatalf("the 1/1 goes at seat 3 (a 1/1 blocker at worst trades), not into a 3/3; got seat %d", d)
	}
}

// With no safe seat, the choice is left to the usual scoring.
func TestSafeAttackTarget_NoSafeSeat(t *testing.T) {
	gs, atk := safeTargetGame(t)
	h := NewYggdrasilHatWithNoise(nil, 50, 0)
	if got := h.safeDefenders(gs, 2, atk, []int{0, 1}); got != nil {
		t.Fatalf("no safe defender: nil, got %v", got)
	}
}

// ChooseAttackers found a lethal swing but each attacker was aimed on its
// own and they spread. From a recorded MAS game (same-127, turn 21):
// seat 3's 14 power against seat 0 at 14 life with no untapped creature,
// and the 8/9 went at another seat (MAS full games: missed_kill).
func TestLethalAttackFocus(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Active, gs.Phase, gs.Step, gs.Turn = 3, "combat", "declare_attackers", 21
	lives := []int{14, 31, 31, 38}
	for i := range gs.Seats {
		gs.Seats[i].Life = lives[i]
	}
	mk := func(seat int, name string, p, tg int, tapped bool) *gameengine.Permanent {
		perm := &gameengine.Permanent{Card: &gameengine.Card{Name: name, Owner: seat, Types: []string{"creature"}, BasePower: p, BaseToughness: tg},
			Controller: seat, Owner: seat, Tapped: tapped, Flags: map[string]int{}, Counters: map[string]int{}}
		gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, perm)
		return perm
	}
	mk(0, "Hashaton, Scarab's Fist", 1, 3, true)
	mk(0, "Pollywog Prodigy", 2, 4, true)
	mk(1, "Elves of Deep Shadow", 1, 1, false)
	mk(2, "Tayam, Luminous Enigma", 3, 3, true)
	atks := []*gameengine.Permanent{mk(3, "Orcish Bowmasters", 1, 1, false), mk(3, "Orc Army", 3, 3, false),
		mk(3, "Kinnan, Bonder Prodigy", 2, 2, false), mk(3, "Super-Skrull", 8, 9, false)}
	h := NewYggdrasilHatWithNoise(nil, 50, 0)
	chosen := h.ChooseAttackers(gs, 3, atks)
	if len(chosen) != 4 {
		t.Fatalf("lethal: all four attack, got %d", len(chosen))
	}
	for _, a := range chosen {
		if d := h.ChooseAttackTarget(gs, 3, a, []int{0, 1, 2}); d != 0 {
			t.Fatalf("%s goes at the player it kills (seat 0), got seat %d", a.Card.Name, d)
		}
	}
}
